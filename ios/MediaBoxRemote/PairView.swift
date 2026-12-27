import SwiftUI

struct PairView: View {
    private let steps = [
        "On the TV, open the clock menu and choose Phone Remote.",
        "Open the Camera on this iPhone and point it at the code.",
        "Tap the yellow link, then Pair.",
    ]

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 32) {
                TVDrawing()
                    .frame(maxWidth: .infinity)
                    .frame(height: 270)
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 24) {
                    Text("Your phone is the remote")
                        .font(.largeTitle.bold())
                    VStack(alignment: .leading, spacing: 18) {
                        ForEach(Array(steps.enumerated()), id: \.offset) { index, step in
                            HStack(alignment: .firstTextBaseline, spacing: 14) {
                                Text("\(index + 1)")
                                    .font(.title3.bold())
                                    .foregroundStyle(Color(hex: 0xf5a81c))
                                    .frame(width: 20, alignment: .leading)
                                Text(step).font(.title3)
                            }
                            .accessibilityElement(children: .combine)
                        }
                    }
                    Text("The phone and the TV must be on the same Wi-Fi.")
                        .foregroundStyle(.white.opacity(0.75))
                }
                .padding(.horizontal, 28)
            }
            .padding(.vertical, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .foregroundStyle(.white)
        .background(Color(hex: 0x1f6f78).ignoresSafeArea())
        .preferredColorScheme(.dark)
    }
}

/// The laptop from the app icon, showing a code.
private struct TVDrawing: View {
    var body: some View {
        Canvas { canvas, size in
            let unit = min(size.width / 200, size.height / 150)
            canvas.translateBy(x: (size.width - 200 * unit) / 2, y: (size.height - 150 * unit) / 2)
            canvas.scaleBy(x: unit, y: unit)
            let cream = GraphicsContext.Shading.color(Color(hex: 0xf1ebe0)), ink = GraphicsContext.Shading.color(Color(hex: 0x12343a))
            canvas.stroke(Path { $0.move(to: CGPoint(x: 72, y: 6)); $0.addLine(to: CGPoint(x: 100, y: 38)); $0.addLine(to: CGPoint(x: 128, y: 6)) },
                          with: cream, style: StrokeStyle(lineWidth: 8, lineCap: .round, lineJoin: .round))
            canvas.fill(Path(roundedRect: CGRect(x: 38, y: 36, width: 124, height: 88), cornerRadius: 12), with: cream)
            canvas.fill(Path(roundedRect: CGRect(x: 48, y: 46, width: 104, height: 68), cornerRadius: 5), with: ink)
            canvas.fill(Path { $0.addLines([CGPoint(x: 14, y: 130), CGPoint(x: 186, y: 130), CGPoint(x: 178, y: 144), CGPoint(x: 22, y: 144)]); $0.closeSubpath() }, with: cream)
            let code = ["11101010111", "10100110101", "11101100111", "00010101000", "10111011010", "01001101101", "10110010110", "00011101001", "11100110110", "10101011011", "11101001101"]
            for (y, row) in code.enumerated() {
                for (x, square) in row.enumerated() where square == "1" {
                    canvas.fill(Path(CGRect(x: 75 + Double(x) * 4.6, y: 54.5 + Double(y) * 4.6, width: 4.7, height: 4.7)), with: .color(Color(hex: 0xf5a81c)))
                }
            }
        }
    }
}

#Preview { PairView() }
