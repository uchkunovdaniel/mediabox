import SwiftUI

/// The colours each app has on the TV. The logos are in Assets.
struct Look {
    let ground: Color
    let on: Color
    /// Which system colours read well on the ground.
    let scheme: ColorScheme

    init(ground: UInt32, on: UInt32) {
        self.ground = Color(hex: ground)
        self.on = Color(hex: on)
        scheme = Self.brightness(on) > 128 ? .dark : .light
    }

    static let home = Look(ground: 0x151517, on: 0xffffff)

    private static let known: [String: Look] = [
        "netflix": Look(ground: 0xc40a16, on: 0xfff1e2),
        "hbomax": Look(ground: 0x1b1a2b, on: 0xffffff),
        "skyshowtime": Look(ground: 0x4a1cab, on: 0xffe9f5),
        "youtube": Look(ground: 0xf1ebe0, on: 0x25211d),
        "disney": Look(ground: 0x0c2a78, on: 0xe9f6ff),
        "prime": Look(ground: 0x0f86c4, on: 0xffffff),
        "appletv": Look(ground: 0x33363d, on: 0xffffff),
        "applemusic": Look(ground: 0xf2506d, on: 0xffffff),
        "spotify": Look(ground: 0x19b955, on: 0x06240f),
        "twitch": Look(ground: 0x6f2ce0, on: 0xffffff),
        "web": Look(ground: 0xf5a81c, on: 0x3a2000),
    ]

    /// Apps you added yourself use the first # colour of their background, as on the TV.
    static func of(_ app: Reply.App) -> Look {
        if let look = known[app.id] { return look }
        guard let match = app.background?.firstMatch(of: /#([0-9a-fA-F]{6})\b/), let hex = UInt32(match.1, radix: 16) else {
            return Look(ground: 0x3d5a80, on: 0xffffff)
        }
        return Look(ground: hex, on: brightness(hex) > 150 ? 0x151517 : 0xffffff)
    }

    private static func brightness(_ hex: UInt32) -> Double {
        Double(hex >> 16) * 0.299 + Double(hex >> 8 & 255) * 0.587 + Double(hex & 255) * 0.114
    }

    static func hasLogo(_ app: Reply.App) -> Bool { known[app.id] != nil && app.id != "web" && (app.label ?? "").isEmpty }
}

extension Color {
    init(hex: UInt32) {
        self.init(red: Double(hex >> 16 & 255) / 255, green: Double(hex >> 8 & 255) / 255, blue: Double(hex & 255) / 255)
    }
}
