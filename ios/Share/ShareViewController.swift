import SwiftUI

/// "Send to TV" in the share sheet: opens the shared page on the Media Box this iPhone is paired with.
final class ShareViewController: UIViewController {
    override func viewDidLoad() {
        super.viewDidLoad()
        let items = extensionContext?.inputItems.compactMap { $0 as? NSExtensionItem } ?? []
        let providers = items.flatMap { $0.attachments ?? [] }
        let caption = items.compactMap { $0.attributedContentText?.string }.joined(separator: " ")
        let host = UIHostingController(rootView: SendView(find: { await SharedLink.find(in: providers, caption: caption) }) { [weak self] in
            self?.extensionContext?.completeRequest(returningItems: nil)
        })
        addChild(host)
        host.view.frame = view.bounds
        host.view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        view.addSubview(host.view)
        host.didMove(toParent: self)
    }
}

private struct SendView: View {
    let find: () async -> URL?
    let close: () -> Void
    @State private var remote = Remote()
    @State private var failure: String?

    var body: some View {
        VStack(spacing: 14) {
            Image(systemName: remote.linkOpened ? "checkmark" : failure == nil ? "tv" : "exclamationmark.triangle")
                .font(.system(size: 44, weight: .semibold))
                .contentTransition(.symbolEffect(.replace))
                .frame(height: 60)
            Text(title).font(.title2.bold())
            if let failure { Text(failure).opacity(0.8) }
            if !remote.linkOpened {
                Button(failure == nil ? "Cancel" : "Done") { remote.pause(); close() }
                    .buttonStyle(.bordered).controlSize(.large).tint(.primary).padding(.top, 8)
            }
        }
        .multilineTextAlignment(.center)
        .padding(32)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color(red: 0.08, green: 0.08, blue: 0.09).ignoresSafeArea())
        .environment(\.colorScheme, .dark)
        .foregroundStyle(.white)
        .sensoryFeedback(.success, trigger: remote.linkOpened) { _, opened in opened }
        .task { await send() }
    }

    private var title: String {
        if remote.linkOpened { return "On the TV" }
        return failure == nil ? "Sending to the TV…" : "It didn’t reach the TV"
    }

    private func send() async {
        guard let box = remote.box else {
            failure = "Open the Media Box app and pair with your TV first. If you’re already paired, open it once while the TV is on."
            return
        }
        guard let link = await find() else {
            failure = "There’s no web address in what you shared."
            return
        }
        remote.open(link: link)
        // Long enough to try each of the box's addresses.
        for _ in 0..<150 where !remote.linkOpened && remote.status != .refused && remote.problem == nil {
            try? await Task.sleep(for: .milliseconds(100))
            if Task.isCancelled { return }
        }
        if remote.linkOpened {
            try? await Task.sleep(for: .seconds(0.9))
            remote.pause()
            close()
        } else {
            failure = remote.status == .refused ? "This iPhone isn’t paired any more. Open the Media Box app to pair again."
                : remote.problem ?? "Can’t find \(box.name). Check that it’s on, and on the same Wi-Fi as this iPhone."
            remote.pause()
        }
    }
}
