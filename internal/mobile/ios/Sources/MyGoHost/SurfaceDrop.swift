// Drops of other apps on a window of native UI: words, links, pictures and
// files dragged in from Photos, Safari, Files or any app. While the drag hovers,
// Go says whether the content takes what it carries there (DragOver); once it is
// let go, the host copies its files and pictures into the app's own temporary
// folder, as their providers hand them only for the moment, and gives Go the
// words and the copies' paths (Drop).

import UIKit
import UniformTypeIdentifiers

extension SurfaceWindow: UIDropInteractionDelegate {
    /// The drop interaction, added once the view is made (SurfaceWindow.init).
    func acceptDrops() {
        addInteraction(UIDropInteraction(delegate: self))
    }

    func dropInteraction(_ interaction: UIDropInteraction, canHandle session: UIDropSession) -> Bool {
        let c = DropCarry(session)
        return c.text || c.files
    }

    func dropInteraction(_ interaction: UIDropInteraction, sessionDidUpdate session: UIDropSession) -> UIDropProposal {
        let p = session.location(in: self)
        let c = DropCarry(session)
        let taken = Go.answer(Event.dragOver(id: id, x: Double(p.x), y: Double(p.y), text: c.text, files: c.files)) { DragOverReply(&$0).taken } ?? false
        return UIDropProposal(operation: taken ? .copy : .forbidden)
    }

    func dropInteraction(_ interaction: UIDropInteraction, sessionDidExit session: UIDropSession) {
        Go.send(Event.dragLeave(id: id))
    }

    func dropInteraction(_ interaction: UIDropInteraction, performDrop session: UIDropSession) {
        let p = session.location(in: self)
        let wid = id
        DropReader.read(session.items.map { $0.itemProvider }) { text, files in
            Go.send(Event.drop(id: wid, x: Double(p.x), y: Double(p.y), text: text, files: files))
        }
    }
}

/// What a drag carries, read from its providers' types without loading anything.
struct DropCarry {
    var text = false
    var files = false

    init(_ session: UIDropSession) {
        for item in session.items {
            switch DropReader.kind(item.itemProvider) {
            case .file: files = true
            case .text: text = true
            case .none: break
            }
        }
    }
}

enum DropReader {
    enum Kind { case file(String), text, none }

    /// How a provider is read: a file of the type it names (pictures, videos,
    /// documents), else words (text, a link), else not at all.
    static func kind(_ p: NSItemProvider) -> Kind {
        let types = p.registeredTypeIdentifiers.compactMap { UTType($0) }
        // A picture as the agents read it best: a PNG or a JPEG where it has one.
        if types.contains(where: { $0.conforms(to: .image) }) {
            for t in [UTType.png, UTType.jpeg] where types.contains(t) { return .file(t.identifier) }
        }
        if let t = types.first(where: { ($0.conforms(to: .data) || $0.conforms(to: .package)) && !$0.conforms(to: .text) && !$0.conforms(to: .url) }) {
            return .file(t.identifier)
        }
        if p.canLoadObject(ofClass: String.self) || p.canLoadObject(ofClass: URL.self) { return .text }
        if let t = types.first(where: { $0.conforms(to: .text) }) { return .file(t.identifier) }
        return .none
    }

    /// The folder the copies go to: a new one for each drop, under the app's
    /// temporary folder, those older than a day cleared first.
    static func folder() -> URL? {
        let fm = FileManager.default
        let root = fm.temporaryDirectory.appendingPathComponent("mygo-drops", isDirectory: true)
        if let old = try? fm.contentsOfDirectory(at: root, includingPropertiesForKeys: [.creationDateKey]) {
            let dayAgo = Date().addingTimeInterval(-86400)
            for u in old {
                if let made = (try? u.resourceValues(forKeys: [.creationDateKey]))?.creationDate, made < dayAgo {
                    try? fm.removeItem(at: u)
                }
            }
        }
        let dir = root.appendingPathComponent(UUID().uuidString, isDirectory: true)
        do {
            try fm.createDirectory(at: dir, withIntermediateDirectories: true)
        } catch {
            return nil
        }
        return dir
    }

    /// A name for a copy that no other copy of the drop has.
    static func name(_ suggested: String?, _ type: String, _ n: Int, in dir: URL) -> URL {
        var base = (suggested ?? "").replacingOccurrences(of: "/", with: "-")
        if base.isEmpty { base = "dropped-\(n + 1)" }
        var url = dir.appendingPathComponent(base)
        if url.pathExtension.isEmpty, let ext = UTType(type)?.preferredFilenameExtension {
            url = url.appendingPathExtension(ext)
        }
        var k = 1
        while FileManager.default.fileExists(atPath: url.path) {
            k += 1
            let stem = url.deletingPathExtension().lastPathComponent
            url = dir.appendingPathComponent("\(stem)-\(k)").appendingPathExtension(url.pathExtension)
        }
        return url
    }

    /// Reads the providers, in order: the words of each joined by a line, the
    /// files copied. Done runs on the main thread once all are read.
    static func read(_ providers: [NSItemProvider], done: @escaping (String, [String]) -> Void) {
        let dir = folder()
        let group = DispatchGroup()
        let lock = NSLock()
        var words = [Int: String]()
        var files = [Int: String]()
        for (n, p) in providers.enumerated() {
            switch kind(p) {
            case .file(let type):
                guard let dir else { continue }
                group.enter()
                _ = p.loadFileRepresentation(forTypeIdentifier: type) { url, _ in
                    defer { group.leave() }
                    guard let url else { return }
                    // The provider's file is gone once this returns: copy it now.
                    lock.lock()
                    let to = name(p.suggestedName, type, n, in: dir)
                    let copied = (try? FileManager.default.copyItem(at: url, to: to)) != nil
                    if copied { files[n] = to.path }
                    lock.unlock()
                }
            case .text:
                group.enter()
                if p.canLoadObject(ofClass: String.self) {
                    _ = p.loadObject(ofClass: String.self) { s, _ in
                        if let s { lock.lock(); words[n] = s; lock.unlock() }
                        group.leave()
                    }
                } else {
                    _ = p.loadObject(ofClass: URL.self) { u, _ in
                        if let u { lock.lock(); words[n] = u.absoluteString; lock.unlock() }
                        group.leave()
                    }
                }
            case .none:
                continue
            }
        }
        group.notify(queue: .main) {
            let text = words.keys.sorted().compactMap { words[$0] }.joined(separator: "\n")
            let paths = files.keys.sorted().compactMap { files[$0] }
            if !text.isEmpty || !paths.isEmpty { done(text, paths) }
        }
    }
}
