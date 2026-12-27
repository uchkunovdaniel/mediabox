import SwiftUI

enum PadMode { case arrows, trackpad }

struct Pad: View {
    let mode: PadMode

    var body: some View {
        switch mode {
        case .arrows: Arrows().padding(.horizontal, 20)
        case .trackpad: Trackpad().padding(.horizontal, 20)
        }
    }
}

private struct Arrows: View {
    @Environment(Remote.self) private var remote
    @State private var presses = 0

    var body: some View {
        GeometryReader { space in
            let size = min(space.size.width, space.size.height, 360)
            ZStack {
                ForEach(Array([(Key.up, "Up", -90.0), (.right, "Right", 0), (.down, "Down", 90), (.left, "Left", 180)].enumerated()), id: \.offset) { _, arrow in
                    Button { tap(arrow.0) } label: {
                        ZStack {
                            Wedge(centre: arrow.2).fill(.primary.opacity(0.12))
                            Image(systemName: "chevron.right").font(.title.bold())
                                .offset(x: size * 0.36).rotationEffect(.degrees(arrow.2))
                        }
                        .contentShape(Wedge(centre: arrow.2))
                    }
                    .buttonStyle(Lit())
                    .buttonRepeatBehavior(.enabled)
                    .accessibilityLabel(arrow.1)
                }
                Button { tap(.enter) } label: {
                    Circle().fill(.primary).overlay { Text("OK").font(.title2.bold()).blendMode(.destinationOut) }.compositingGroup()
                }
                .buttonStyle(Pressable())
                .frame(width: size * 0.4)
                .accessibilityLabel("OK")
            }
            .frame(width: size, height: size)
            .position(x: space.size.width / 2, y: space.size.height / 2)
        }
        .sensoryFeedback(.impact(weight: .light), trigger: presses)
    }

    private func tap(_ key: Key) {
        presses += 1
        remote.press(key)
    }
}

private struct Lit: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label.opacity(configuration.isPressed ? 0.5 : 1)
    }
}

/// A quarter of a ring, with a straight gap to its neighbours.
private struct Wedge: Shape {
    let centre: Double

    nonisolated func path(in rect: CGRect) -> Path {
        let outer = min(rect.width, rect.height) / 2, inner = outer * 0.46, gap = 3.0
        let middle = CGPoint(x: rect.midX, y: rect.midY)
        let a = asin(gap / outer) * 180 / .pi, b = asin(gap / inner) * 180 / .pi
        return Path {
            $0.addArc(center: middle, radius: outer, startAngle: .degrees(centre - 45 + a), endAngle: .degrees(centre + 45 - a), clockwise: false)
            $0.addArc(center: middle, radius: inner, startAngle: .degrees(centre + 45 - b), endAngle: .degrees(centre - 45 + b), clockwise: true)
            $0.closeSubpath()
        }
    }
}

private struct Trackpad: View {
    @Environment(Remote.self) private var remote
    @State private var clicks = 0

    var body: some View {
        RoundedRectangle(cornerRadius: 32)
            .fill(.primary.opacity(0.12))
            .overlay {
                Text("Move with one finger, tap to click.\nScroll with two.")
                    .font(.subheadline).multilineTextAlignment(.center).opacity(0.7).padding()
            }
            .overlay {
                TouchSurface(move: { remote.send(Command(t: "move", x: $0, y: $1)) },
                             scroll: { remote.send(Command(t: "scroll", x: $0, y: $1)) },
                             click: { clicks += 1; remote.send(Command(t: "click", id: $0 ? "right" : nil)) })
            }
            .sensoryFeedback(.impact(weight: .light), trigger: clicks)
            .accessibilityElement()
            .accessibilityLabel("Trackpad")
            .accessibilityHint("Moves the pointer on the TV")
            .accessibilityAddTraits(.allowsDirectInteraction)
    }
}

/// Turns finger movement into whole steps, keeping the remainder so slow moves aren't lost.
struct Glide {
    private var rest = CGPoint.zero

    mutating func take(_ dx: Double, _ dy: Double) -> (x: Int, y: Int)? {
        rest.x += dx
        rest.y += dy
        let x = rest.x.rounded(.towardZero), y = rest.y.rounded(.towardZero)
        guard x != 0 || y != 0 else { return nil }
        rest.x -= x
        rest.y -= y
        return (Int(x), Int(y))
    }

    /// Slow is precise; a quick swipe crosses the TV.
    static func gain(speed: Double) -> Double { min(4.5, 1.2 + speed / 450) }
}

private struct TouchSurface: UIViewRepresentable {
    let move: (Int, Int) -> Void
    let scroll: (Int, Int) -> Void
    let click: (_ right: Bool) -> Void

    func makeCoordinator() -> Coordinator { Coordinator(self) }

    func makeUIView(context: Context) -> UIView {
        let view = UIView()
        view.isMultipleTouchEnabled = true
        let one = UIPanGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.moved))
        one.maximumNumberOfTouches = 1
        let two = UIPanGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.scrolled))
        two.minimumNumberOfTouches = 2
        two.maximumNumberOfTouches = 2
        let tap = UITapGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.tapped))
        let twoTap = UITapGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.rightTapped))
        twoTap.numberOfTouchesRequired = 2
        for gesture in [one, two, tap, twoTap] { view.addGestureRecognizer(gesture) }
        return view
    }

    func updateUIView(_: UIView, context: Context) { context.coordinator.surface = self }

    final class Coordinator: NSObject {
        var surface: TouchSurface
        private var glide = Glide()
        private var wheel = Glide()

        init(_ surface: TouchSurface) { self.surface = surface }

        @objc func moved(_ pan: UIPanGestureRecognizer) {
            if pan.state == .began { glide = Glide() }
            let d = pan.translation(in: pan.view), v = pan.velocity(in: pan.view)
            pan.setTranslation(.zero, in: pan.view)
            let gain = Glide.gain(speed: hypot(v.x, v.y))
            if let step = glide.take(d.x * gain, d.y * gain) { surface.move(step.x, step.y) }
        }

        @objc func scrolled(_ pan: UIPanGestureRecognizer) {
            if pan.state == .began { wheel = Glide() }
            let d = pan.translation(in: pan.view)
            pan.setTranslation(.zero, in: pan.view)
            // Content follows the fingers, one wheel step for every 24 points.
            if let step = wheel.take(-d.x / 24, -d.y / 24) { surface.scroll(step.x, step.y) }
        }

        @objc func tapped() { surface.click(false) }
        @objc func rightTapped() { surface.click(true) }
    }
}
