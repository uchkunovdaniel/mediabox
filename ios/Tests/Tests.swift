import Foundation
import Testing
@testable import MediaBoxRemote

private nonisolated let print43 = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

struct LinkTests {
    @Test func `reads the code on the TV`() throws {
        let box = try #require(Box(link: URL(string: "mediabox://pair?h=192.168.1.20~debian.local&p=47801&f=\(print43)&k=a-b_c")!))
        #expect(box.hosts == ["192.168.1.20", "debian.local"])
        #expect(box.port == 47801)
        #expect(box.fingerprint == Data(count: 32))
        #expect(box.key == "a-b_c")
    }

    @Test(arguments: [
        "https://pair?h=a&p=1&f=\(print43)&k=x", "mediabox://other?h=a&p=1&f=\(print43)&k=x", "mediabox://pair",
        "mediabox://pair?h=&p=1&f=\(print43)&k=x", "mediabox://pair?h=a&p=0&f=\(print43)&k=x", "mediabox://pair?h=a&p=99999&f=\(print43)&k=x",
        "mediabox://pair?h=a&p=1&f=AAAA&k=x", "mediabox://pair?h=a&p=1&f=\(print43)&k=",
    ])
    func `refuses anything else`(link: String) {
        #expect(Box(link: URL(string: link)!) == nil)
    }
}

struct StreamTests {
    @Test func `puts split lines back together`() {
        var buffer = LineBuffer()
        #expect(buffer.add(Data("one\ntw".utf8)).map { String(decoding: $0, as: UTF8.self) } == ["one"])
        #expect(buffer.add(Data("o\n\nthree".utf8)).map { String(decoding: $0, as: UTF8.self) } == ["two", ""])
        #expect(buffer.add(Data("\n".utf8)).map { String(decoding: $0, as: UTF8.self) } == ["three"])
    }

    @Test func `sends only what a command needs`() throws {
        let sent = try JSONSerialization.jsonObject(with: JSONEncoder().encode(Command(t: "move", x: -3, y: 0))) as? [String: AnyHashable]
        #expect(sent == ["t": "move", "x": -3, "y": 0])
    }
}

struct GlideTests {
    @Test func `slow movement adds up`() {
        var glide = Glide()
        var total = 0
        for _ in 0..<100 { total += glide.take(0.3, 0)?.x ?? 0 }
        #expect((29...30).contains(total))
    }

    @Test func `faster fingers go further`() {
        #expect(Glide.gain(speed: 0) < Glide.gain(speed: 800))
        #expect(Glide.gain(speed: 100_000) == 4.5)
    }
}

struct SharedLinkTests {
    @Test(arguments: [
        ("Watch this https://youtu.be/abc?si=1 tonight", "https://youtu.be/abc?si=1"),
        ("me@example.com or http://example.com/a", "http://example.com/a"),
    ])
    func `finds the address in a sentence`(text: String, address: String) {
        #expect(SharedLink.first(in: text)?.absoluteString == address)
    }

    @Test(arguments: ["no address", "me@example.com", "tel:123", "file:///etc/hosts"])
    func `ignores anything else`(text: String) {
        #expect(SharedLink.first(in: text) == nil)
    }
}
