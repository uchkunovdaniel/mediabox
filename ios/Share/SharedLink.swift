import Foundation
import UniformTypeIdentifiers

enum SharedLink {
    /// The shared page's address. Some apps share it as an address, others inside a sentence.
    static func find(in providers: [NSItemProvider], caption: String) async -> URL? {
        for provider in providers where provider.hasItemConformingToTypeIdentifier(UTType.url.identifier) {
            let url: URL? = await withCheckedContinuation { done in
                _ = provider.loadObject(ofClass: URL.self) { url, _ in done.resume(returning: url) }
            }
            if let url, isWeb(url) { return url }
        }
        for provider in providers where provider.hasItemConformingToTypeIdentifier(UTType.text.identifier) {
            // Text arrives as a string, as bytes or as a file, depending on the app.
            let text: String? = await withCheckedContinuation { done in
                provider.loadItem(forTypeIdentifier: UTType.text.identifier) { item, _ in
                    switch item {
                    case let text as String: done.resume(returning: text)
                    case let data as Data: done.resume(returning: String(data: data, encoding: .utf8))
                    case let file as URL: done.resume(returning: try? String(contentsOf: file, encoding: .utf8))
                    case let rich as NSAttributedString: done.resume(returning: rich.string)
                    default: done.resume(returning: nil)
                    }
                }
            }
            if let text, let url = first(in: text) { return url }
        }
        return first(in: caption)
    }

    static func first(in text: String) -> URL? {
        let detector = try? NSDataDetector(types: NSTextCheckingResult.CheckingType.link.rawValue)
        let found = detector?.matches(in: text, range: NSRange(text.startIndex..., in: text)) ?? []
        return found.lazy.compactMap(\.url).first(where: isWeb)
    }

    static func isWeb(_ url: URL) -> Bool { ["http", "https"].contains(url.scheme?.lowercased()) && url.host() != nil }
}
