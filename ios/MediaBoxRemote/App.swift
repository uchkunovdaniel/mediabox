import SwiftUI

@main
struct MediaBoxRemoteApp: App {
    @State private var remote = Remote()
    @State private var offered: Box?
    @Environment(\.scenePhase) private var phase

    var body: some Scene {
        WindowGroup {
            Group {
                if remote.box == nil { PairView() } else { RemoteView() }
            }
            .environment(remote)
            .onOpenURL { offered = Box(link: $0) }
            // Any website can open a link, so never pair without asking.
            .alert("Pair with this Media Box?", isPresented: Binding { offered != nil } set: { if !$0 { offered = nil } }, presenting: offered) { box in
                Button("Pair") { remote.pair(with: box) }
                Button("Cancel", role: .cancel) {}
            } message: { _ in
                Text("Only continue if you just scanned the code on your own TV.")
            }
            .onChange(of: phase, initial: true) {
                switch phase {
                case .active: remote.resume()
                case .background: remote.pause()
                default: break
                }
            }
        }
    }
}
