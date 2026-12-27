import SwiftUI

struct RemoteView: View {
    @Environment(Remote.self) private var remote
    @State private var mode = PadMode.arrows
    @State private var typing = false

    private var look: Look { remote.runningApp.map(Look.of) ?? .home }
    private var live: Bool { remote.status == .connected }

    var body: some View {
        VStack(spacing: 18) {
            Header()
            if live || !remote.apps.isEmpty { AppStrip() }
            ZStack {
                if live { Pad(mode: mode) } else { Trouble() }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            if remote.hasPointer {
                Picker("Control", selection: $mode) {
                    Text("Arrows").tag(PadMode.arrows)
                    Text("Trackpad").tag(PadMode.trackpad)
                }
                .pickerStyle(.segmented)
                .padding(.horizontal, 20)
            }
            Controls(typing: $typing)
        }
        .padding(.vertical, 8)
        .foregroundStyle(look.on)
        .background(look.ground.ignoresSafeArea())
        .environment(\.colorScheme, look.scheme)
        .overlay(alignment: .top) { Notice() }
        .animation(.smooth(duration: 0.35), value: remote.running)
        .sheet(isPresented: $typing) { TypingSheet() }
        // The home screen is made for arrows, the services' sites for a pointer.
        .onChange(of: remote.running == nil) { _, home in mode = home || !remote.hasPointer ? .arrows : .trackpad }
    }
}

private struct Header: View {
    @Environment(Remote.self) private var remote
    @State private var confirming: Confirm?

    private enum Confirm: String, Identifiable {
        case restart = "Restart", shutdown = "Shut Down", unpair = "Unpair"
        var id: Self { self }
    }

    var body: some View {
        HStack {
            VStack(alignment: .leading, spacing: 2) {
                Text(remote.runningApp?.name ?? "Home").font(.title2.bold())
                Text(subtitle).font(.subheadline).opacity(0.75)
            }
            .accessibilityElement(children: .combine)
            Spacer()
            Menu {
                Section {
                    if remote.canSleep { Button("Sleep", systemImage: "moon") { remote.power("sleep") } }
                    Button("Restart", systemImage: "arrow.clockwise") { confirming = .restart }
                    Button("Shut Down", systemImage: "power") { confirming = .shutdown }
                }
                .disabled(remote.status != .connected)
                Button("Unpair This iPhone", systemImage: "iphone.slash", role: .destructive) { confirming = .unpair }
            } label: {
                Image(systemName: "power").font(.title3.weight(.semibold)).frame(width: 48, height: 48)
                    .background(.primary.opacity(0.12), in: .circle)
            }
            .accessibilityLabel("Power and pairing")
        }
        .padding(.horizontal, 20)
        .alert(confirming.map { "\($0.rawValue)?" } ?? "", isPresented: Binding { confirming != nil } set: { if !$0 { confirming = nil } }, presenting: confirming) { what in
            Button(what.rawValue, role: .destructive) {
                switch what {
                case .restart: remote.power("restart")
                case .shutdown: remote.power("shutdown")
                case .unpair: remote.unpair()
                }
            }
            Button("Cancel", role: .cancel) {}
        } message: { what in
            switch what {
            case .restart: Text("Anything playing on the TV will stop.")
            case .shutdown: Text("You’ll need to press the laptop’s power button to turn it on again.")
            case .unpair: Text("To use this iPhone again, scan the code on the TV.")
            }
        }
    }

    private var subtitle: String {
        switch remote.status {
        case .connected: remote.box?.name ?? ""
        case .connecting: "Connecting…"
        default: "Not connected"
        }
    }
}

private struct AppStrip: View {
    @Environment(Remote.self) private var remote

    var body: some View {
        ScrollViewReader { scroller in
            ScrollView(.horizontal) {
                HStack(spacing: 12) {
                    ForEach(remote.apps) { app in
                        Button { remote.open(app) } label: { Tile(app: app, isOpen: app.id == remote.running) }
                            .buttonStyle(Pressable())
                            .id(app.id)
                    }
                }
                .padding(.horizontal, 20)
                .padding(.vertical, 5)
            }
            .scrollIndicators(.hidden)
            .disabled(remote.status != .connected)
            .onChange(of: remote.running, initial: true) { _, id in
                // A moment later, because the tiles may not be laid out yet.
                Task { withAnimation { scroller.scrollTo(id, anchor: .center) } }
            }
        }
        .sensoryFeedback(.impact(weight: .medium), trigger: remote.running)
    }
}

private struct Tile: View {
    let app: Reply.App
    let isOpen: Bool

    var body: some View {
        let look = Look.of(app)
        ZStack {
            RoundedRectangle(cornerRadius: 14).fill(look.ground)
            if Look.hasLogo(app) {
                Image(app.id).resizable().scaledToFit().frame(maxWidth: 82, maxHeight: 34)
            } else {
                Text(app.name).font(.subheadline.bold()).foregroundStyle(look.on).lineLimit(2).minimumScaleFactor(0.7).multilineTextAlignment(.center).padding(8)
            }
        }
        .frame(width: 112, height: 68)
        // On its own colour an open app's tile would vanish without an edge.
        .overlay { RoundedRectangle(cornerRadius: 17).inset(by: isOpen ? -4 : 0.5).stroke(.primary.opacity(isOpen ? 1 : 0.14), lineWidth: isOpen ? 2.5 : 1) }
        .contentShape(.rect(cornerRadius: 14))
        .accessibilityElement()
        .accessibilityLabel(app.name)
        .accessibilityAddTraits(isOpen ? .isSelected : [])
    }
}

private struct Controls: View {
    @Environment(Remote.self) private var remote
    @Binding var typing: Bool

    var body: some View {
        VStack(spacing: 12) {
            HStack(spacing: 12) {
                RoundKey("Back", "arrow.uturn.backward") { remote.press(.back) }
                RoundKey("Home", "house.fill") { remote.home() }
                RoundKey("Play or pause", "playpause.fill") { remote.press(.play) }
                    .disabled(!remote.hasPointer || remote.running == nil)
            }
            HStack(spacing: 12) {
                RoundKey("Volume down", "speaker.minus.fill") { remote.press(.volumeDown) }.buttonRepeatBehavior(.enabled)
                RoundKey("Mute", "speaker.slash.fill") { remote.press(.mute) }
                RoundKey("Volume up", "speaker.plus.fill") { remote.press(.volumeUp) }.buttonRepeatBehavior(.enabled)
                RoundKey("Full screen", "arrow.up.left.and.arrow.down.right") { remote.press(.fullscreen) }.disabled(remote.running == nil)
                RoundKey("Keyboard", "keyboard") { typing = true }
            }
            .disabled(!remote.hasPointer)
        }
        .padding(.horizontal, 20)
        .disabled(remote.status != .connected)
    }
}

private struct RoundKey: View {
    let name: String, symbol: String
    let action: () -> Void
    @State private var presses = 0
    @Environment(\.isEnabled) private var isEnabled

    init(_ name: String, _ symbol: String, action: @escaping () -> Void) {
        (self.name, self.symbol, self.action) = (name, symbol, action)
    }

    var body: some View {
        Button { presses += 1; action() } label: {
            Image(systemName: symbol)
                .font(.title3.weight(.semibold))
                .frame(maxWidth: .infinity, minHeight: 58)
                .background(.primary.opacity(0.12), in: .rect(cornerRadius: 20))
                .opacity(isEnabled ? 1 : 0.4)
        }
        .buttonStyle(Pressable())
        .accessibilityLabel(name)
        .sensoryFeedback(.impact(weight: .light), trigger: presses)
    }
}

struct Pressable: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .scaleEffect(configuration.isPressed ? 0.95 : 1)
            .brightness(configuration.isPressed ? 0.08 : 0)
            .animation(.snappy(duration: 0.18), value: configuration.isPressed)
    }
}

/// Shown in place of the pad when there is nothing to control.
private struct Trouble: View {
    @Environment(Remote.self) private var remote

    var body: some View {
        switch remote.status {
        case .refused:
            message("Pair again", "This iPhone isn’t paired, or the code was too old. Show a new code on the TV and scan it with the Camera.") {
                Button("Start Over") { remote.unpair() }
            }
        case .offline:
            switch remote.obstacle {
            case .closed:
                message("Show the code again", "\(name) is there, but it isn’t listening for this iPhone. On the TV, open Phone Remote and scan the code. Keep it on screen until you’re paired.") {
                    Button("Start Over") { remote.unpair() }
                }
            case .blocked:
                message("Allow Local Network", "This app needs it to reach your TV. Turn on Local Network in Settings, then come back.") {
                    settings
                }
            case .silent:
                message("Can’t find \(name)", "Nothing answers at \(remote.box?.hosts.first ?? "its address"). Check that it’s on, and that this iPhone is on the same Wi-Fi and not a guest network.") {
                    settings
                }
            }
        default:
            ProgressView().controlSize(.large).tint(.primary)
        }
    }

    private var name: String { remote.box?.name ?? "Media Box" }

    private var settings: some View {
        Button("Open Settings") { UIApplication.shared.open(URL(string: UIApplication.openSettingsURLString)!) }
    }

    private func message(_ title: String, _ text: String, @ViewBuilder action: () -> some View) -> some View {
        VStack(spacing: 12) {
            Text(title).font(.title2.bold())
            Text(text).opacity(0.8)
            action().buttonStyle(.bordered).controlSize(.large).tint(.primary).padding(.top, 8)
        }
        .multilineTextAlignment(.center)
        .padding(.horizontal, 36)
    }
}

private struct Notice: View {
    @Environment(Remote.self) private var remote

    var body: some View {
        ZStack {
            if let text = remote.problem {
                Text(text)
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(.black)
                    .padding(.horizontal, 18).padding(.vertical, 12)
                    .background(.white, in: .rect(cornerRadius: 18))
                    .padding(.horizontal, 20)
                    .transition(.move(edge: .top).combined(with: .opacity))
            }
        }
        .animation(.smooth(duration: 0.3), value: remote.problem)
    }
}

private struct TypingSheet: View {
    @Environment(Remote.self) private var remote
    @Environment(\.dismiss) private var dismiss
    @State private var text = ""
    @State private var hidden = false
    @FocusState private var focused: Bool

    var body: some View {
        NavigationStack {
            VStack(alignment: .leading, spacing: 16) {
                HStack {
                    Group {
                        if hidden { SecureField("Type here", text: $text) } else { TextField("Type here", text: $text) }
                    }
                    .focused($focused)
                    .autocorrectionDisabled()
                    .textInputAutocapitalization(.never)
                    .submitLabel(.send)
                    .onSubmit(sendText)
                    Button(hidden ? "Show text" : "Hide text", systemImage: hidden ? "eye.slash" : "eye") { hidden.toggle(); focused = true }
                        .labelStyle(.iconOnly).foregroundStyle(.secondary).frame(width: 44, height: 44)
                }
                .font(.title3)
                .padding(.leading, 16).padding(.trailing, 6).padding(.vertical, 4)
                .background(.fill.tertiary, in: .rect(cornerRadius: 16))
                Text("First choose a text box on the TV. Your text is typed there when you send it.")
                    .font(.footnote).foregroundStyle(.secondary)
                HStack(spacing: 12) {
                    Button("Delete") { remote.press(.delete) }.buttonRepeatBehavior(.enabled)
                    Button("Next Box") { remote.press(.tab) }
                    Button("Enter") { remote.press(.enter) }
                }
                .buttonStyle(.bordered).controlSize(.large).tint(.primary)
                Spacer(minLength: 0)
            }
            .padding(20)
            .navigationTitle("Type on the TV")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Done") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) { Button("Send", action: sendText).disabled(text.isEmpty) }
            }
        }
        .presentationDetents([.height(290)])
        .presentationBackground(Color(hex: 0x1c1c1e))
        .preferredColorScheme(.dark)
        .onAppear { focused = true }
    }

    private func sendText() {
        guard !text.isEmpty else { return }
        remote.type(text)
        text = ""
        focused = true
    }
}
