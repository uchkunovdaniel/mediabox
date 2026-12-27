import CryptoKit
import Network
import Observation
import UIKit

/// The connection to the box, and what the box last told us.
@Observable
final class Remote {
    enum Status: Equatable {
        case unpaired, connecting, connected
        case offline
        /// The box no longer knows this phone, or the code was used or too old.
        case refused
    }

    private(set) var status: Status
    private(set) var box: Box?
    private(set) var apps: [Reply.App] = []
    /// The open app's id, or nil on the home screen.
    private(set) var running: String?
    private(set) var hasPointer = true
    private(set) var canSleep = true
    private(set) var problem: String?
    /// The page sent with `open(link:)` is on the TV.
    private(set) var linkOpened = false
    /// Why the box can't be reached, as far as this phone can tell.
    private(set) var obstacle = Obstacle.silent

    enum Obstacle {
        /// Nothing answers at the box's addresses.
        case silent
        /// The computer answers, but Media Box isn't listening for phones.
        case closed
        /// iOS doesn't let this app use the local network.
        case blocked
    }

    @ObservationIgnored private var link: NWConnection?
    @ObservationIgnored private var page: URL?
    @ObservationIgnored private var lines = LineBuffer()
    @ObservationIgnored private var hostIndex = 0
    @ObservationIgnored private var active = false
    @ObservationIgnored private var retry: Task<Void, Never>?
    @ObservationIgnored private var pulse: Task<Void, Never>?
    @ObservationIgnored private var heard = Date.now
    @ObservationIgnored private var clearProblem: Task<Void, Never>?

    init(box: Box? = BoxStore.load()) {
        self.box = box
        status = box == nil ? .unpaired : .connecting
    }

    /// What the TV shows. The box can also open things that aren't in the list.
    var runningName: String {
        switch running {
        case nil: "Home"
        case "link": "Web Page"
        case "terminal": "Terminal"
        default: runningApp?.name ?? "Open App"
        }
    }

    var runningApp: Reply.App? { apps.first { $0.id == running } }

    // MARK: Pairing

    func pair(with new: Box) {
        disconnect()
        obstacle = .silent
        box = new // kept in the Keychain once the box has accepted it
        apps = []
        running = nil
        hostIndex = 0
        active = true
        connect()
    }

    func unpair() {
        if status == .connected { send(Command(t: "leave")) }
        let old = link
        link = nil
        Task { // let the goodbye leave first
            try? await Task.sleep(for: .milliseconds(400))
            old?.cancel()
        }
        disconnect()
        BoxStore.save(nil)
        box = nil
        apps = []
        running = nil
        status = .unpaired
    }

    // MARK: Connection

    func resume() {
        active = true
        if box != nil, link == nil, status != .refused { connect() }
    }

    func pause() {
        active = false
        disconnect()
    }

    private func disconnect() {
        retry?.cancel()
        pulse?.cancel()
        link?.stateUpdateHandler = nil
        link?.cancel()
        link = nil
    }

    func connect() {
        guard let box else { return }
        disconnect()
        if status != .offline { status = .connecting }
        lines = LineBuffer()
        let host = box.hosts[hostIndex % box.hosts.count]
        let connection = NWConnection(host: NWEndpoint.Host(host), port: NWEndpoint.Port(rawValue: box.port)!, using: Self.pinned(to: box.fingerprint))
        link = connection
        // Every callback arrives on the main queue, so it is safe to assume the main actor.
        connection.stateUpdateHandler = { [weak self] state in
            MainActor.assumeIsolated { self?.changed(to: state, of: connection) }
        }
        connection.start(queue: .main)
        retry = Task {
            try? await Task.sleep(for: .seconds(4))
            guard !Task.isCancelled, link === connection, status != .connected else { return }
            if hostIndex % box.hosts.count == 0 { obstacle = .silent }
            failed(connection)
        }
    }

    /// TLS 1.3 that accepts exactly one certificate: the one whose fingerprint was in the code on the TV.
    private static func pinned(to fingerprint: Data) -> NWParameters {
        let tls = NWProtocolTLS.Options()
        sec_protocol_options_set_min_tls_protocol_version(tls.securityProtocolOptions, .TLSv13)
        sec_protocol_options_set_verify_block(tls.securityProtocolOptions, { _, trust, done in
            let chain = SecTrustCopyCertificateChain(sec_trust_copy_ref(trust).takeRetainedValue()) as? [SecCertificate]
            let print = chain?.first.map { Data(SHA256.hash(data: SecCertificateCopyData($0) as Data)) }
            done(print == fingerprint)
        }, .main)
        let tcp = NWProtocolTCP.Options()
        tcp.noDelay = true // small messages must not wait for company
        tcp.connectionTimeout = 4
        return NWParameters(tls: tls, tcp: tcp)
    }

    private func changed(to state: NWConnection.State, of connection: NWConnection) {
        guard connection === link else { return }
        switch state {
        case .ready:
            heard = .now
            send(Command(t: "hello", key: box?.key, name: UIDevice.current.name))
            receive(on: connection)
        case .failed(let error), .waiting(let error):
            if case .posix(.ECONNREFUSED) = error {
                obstacle = .closed
            } else if connection.currentPath?.unsatisfiedReason == .localNetworkDenied {
                obstacle = .blocked
            } else if hostIndex % (box?.hosts.count ?? 1) == 0 { // the first address is the one that matters
                obstacle = .silent
            }
            failed(connection)
        default:
            break
        }
    }

    private func receive(on connection: NWConnection) {
        connection.receive(minimumIncompleteLength: 1, maximumLength: 65536) { [weak self] data, _, isComplete, error in
            MainActor.assumeIsolated {
                guard let self, connection === self.link else { return }
                for line in self.lines.add(data ?? Data()) {
                    if let reply = try? JSONDecoder().decode(Reply.self, from: line) { self.handle(reply) }
                }
                guard connection === self.link else { return }
                if isComplete || error != nil { self.failed(connection) } else { self.receive(on: connection) }
            }
        }
    }

    private func failed(_ connection: NWConnection) {
        guard connection === link else { return }
        let wasConnected = status == .connected
        disconnect()
        if !wasConnected { hostIndex += 1 }
        status = wasConnected || hostIndex < (box?.hosts.count ?? 1) ? .connecting : .offline
        guard active else { return }
        retry = Task {
            try? await Task.sleep(for: .seconds(status == .offline ? 2 : 0.3))
            if !Task.isCancelled { connect() }
        }
    }

    private func handle(_ reply: Reply) {
        heard = .now
        switch reply.t {
        case "welcome":
            guard var box else { return }
            if let key = reply.key, !key.isEmpty { box.key = key }
            if let name = reply.name, !name.isEmpty { box.name = name }
            if let hosts = reply.hosts, !hosts.isEmpty { box.hosts = hosts }
            hostIndex = 0
            self.box = box
            BoxStore.save(box)
            apps = reply.apps ?? []
            hasPointer = reply.pointer ?? false
            canSleep = reply.sleep ?? true
            status = .connected
            retry?.cancel()
            startPulse()
            if let page {
                if reply.links == true { send(Command(t: "link", s: page.absoluteString)) } else { show(problem: "Update Media Box on the laptop first.") }
            }
        case "opened":
            linkOpened = true
            page = nil
        case "state":
            running = reply.id.flatMap { $0.isEmpty ? nil : $0 }
        case "refused":
            disconnect()
            status = .refused
        case "error":
            show(problem: reply.s ?? "That didn’t work.")
        default:
            break
        }
    }

    private func startPulse() {
        pulse = Task {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(15))
                guard !Task.isCancelled, let link else { return }
                if heard.timeIntervalSinceNow < -35 { return failed(link) }
                send(Command(t: "ping"))
            }
        }
    }

    private func show(problem text: String) {
        problem = text
        clearProblem?.cancel()
        clearProblem = Task {
            try? await Task.sleep(for: .seconds(4))
            if !Task.isCancelled { problem = nil }
        }
    }

    // MARK: Controls

    func send(_ command: Command) {
        guard let link, var data = try? JSONEncoder().encode(command) else { return }
        data.append(10)
        link.send(content: data, completion: .contentProcessed { _ in })
    }

    func press(_ key: Key) { send(Command(t: "key", id: key.rawValue)) }
    func open(_ app: Reply.App) { send(Command(t: "open", id: app.id)) }
    /// Connects, then opens a web page on the TV.
    func open(link url: URL) {
        page = url
        linkOpened = false
        resume()
    }

    func home() { send(Command(t: "home")) }
    func power(_ action: String) { send(Command(t: "power", id: action)) }
    func type(_ text: String) { send(Command(t: "text", s: text)) }
}

enum Key: String {
    case up, down, left, right, enter, back, play, fullscreen, delete, tab
    case volumeUp = "volup", volumeDown = "voldown", mute
}
