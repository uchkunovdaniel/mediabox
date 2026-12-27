import Foundation
import Security

/// A Media Box this phone is paired with, or is about to be.
struct Box: Codable, Equatable {
    var name = "Media Box"
    var hosts: [String]
    var port: UInt16
    /// SHA-256 of the box's certificate. It came from the TV's screen, so it proves we reached the right box.
    var fingerprint: Data
    /// The one-time code's key at first, then the lasting key the box swaps it for.
    var key: String
}

extension Box {
    /// Reads the link in the code shown on the TV.
    init?(link: URL) {
        guard link.scheme == "mediabox", link.host() == "pair",
              let items = URLComponents(url: link, resolvingAgainstBaseURL: false)?.queryItems else { return nil }
        func value(_ name: String) -> String { items.first { $0.name == name }?.value ?? "" }
        let hosts = value("h").split(separator: "~").map(String.init)
        guard !hosts.isEmpty, let port = UInt16(value("p")), port > 0,
              let print = Data(base64URL: value("f")), print.count == 32, !value("k").isEmpty else { return nil }
        self.init(hosts: hosts, port: port, fingerprint: print, key: value("k"))
    }
}

extension Data {
    init?(base64URL text: String) {
        let plain = text.replacing("-", with: "+").replacing("_", with: "/")
        self.init(base64Encoded: plain + String(repeating: "=", count: (4 - plain.count % 4) % 4))
    }
}

/// Keeps the paired box in the Keychain, on this phone only. New items go to the first
/// group in the entitlements, which the share button can read too.
enum BoxStore {
    private static let query: [CFString: Any] = [kSecClass: kSecClassGenericPassword, kSecAttrService: "mediabox", kSecAttrAccount: "box"]

    static func load() -> Box? {
        var found: CFTypeRef?
        let ask = query.merging([kSecReturnData: true]) { $1 }
        guard SecItemCopyMatching(ask as CFDictionary, &found) == errSecSuccess, let data = found as? Data else { return nil }
        return try? JSONDecoder().decode(Box.self, from: data)
    }

    static func save(_ box: Box?) {
        SecItemDelete(query as CFDictionary)
        guard let box, let data = try? JSONEncoder().encode(box) else { return }
        let item = query.merging([kSecValueData: data, kSecAttrAccessible: kSecAttrAccessibleWhenUnlockedThisDeviceOnly]) { $1 }
        SecItemAdd(item as CFDictionary, nil)
    }
}

/// One line sent to the box.
struct Command: Encodable, Equatable {
    var t: String
    var key: String?
    var name: String?
    var id: String?
    var s: String?
    var x: Int?
    var y: Int?
}

/// One line from the box.
struct Reply: Decodable {
    struct App: Decodable, Identifiable, Equatable {
        let id: String
        let name: String
        var background: String?
        /// Set when the app has a name of its own, which its logo wouldn't show.
        var label: String?
    }
    let t: String
    var id: String?
    var s: String?
    var key: String?
    var name: String?
    var hosts: [String]?
    var apps: [App]?
    var pointer: Bool?
    var sleep: Bool?
    var links: Bool?
}

/// Cuts a stream of bytes into lines.
struct LineBuffer {
    private var rest = Data()

    mutating func add(_ data: Data) -> [Data] {
        rest.append(data)
        var lines = rest.split(separator: 10, omittingEmptySubsequences: false).map { Data($0) }
        rest = lines.removeLast()
        return lines
    }
}
