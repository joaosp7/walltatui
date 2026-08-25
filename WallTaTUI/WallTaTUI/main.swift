import AppKit
import Combine
import Foundation
import SwiftTUI

struct WallpaperImage: Identifiable {
    let url: URL
    var id: String { url.path }
    var name: String { url.lastPathComponent }
}

final class ImageCatalog {
    let folder: URL
    private let fileManager = FileManager.default
    private let extensions: Set<String> = ["png", "jpg", "jpeg", "heic", "gif", "tif", "tiff", "webp", "nef"]

    init() throws {
        guard let documents = fileManager.urls(for: .documentDirectory, in: .userDomainMask).first else {
            throw CatalogError.documentsUnavailable
        }
        folder = documents.appendingPathComponent("WallTaTui", isDirectory: true)
        try fileManager.createDirectory(at: folder, withIntermediateDirectories: true)
    }

    func load() throws -> [WallpaperImage] {
        try fileManager.contentsOfDirectory(at: folder, includingPropertiesForKeys: [.isRegularFileKey])
            .filter { extensions.contains($0.pathExtension.lowercased()) }
            .filter { url in
                (try? url.resourceValues(forKeys: [.isRegularFileKey]).isRegularFile) == true
            }
            .sorted { $0.lastPathComponent.localizedStandardCompare($1.lastPathComponent) == .orderedAscending }
            .map(WallpaperImage.init(url:))
    }

    enum CatalogError: LocalizedError {
        case documentsUnavailable
        var errorDescription: String? { "Could not locate the Documents folder." }
    }
}

final class WallpaperService {
    func apply(_ image: WallpaperImage) -> Result<Void, Error> {
        do {
            for screen in NSScreen.screens {
                try NSWorkspace.shared.setDesktopImageURL(image.url, for: screen, options: [:])
            }
            return .success(())
        } catch {
            return .failure(error)
        }
    }
}

enum PreviewRenderer {
    static func render(_ url: URL, width: Int = 34, height: Int = 16) -> [AttributedString] {
        guard let image = NSImage(contentsOf: url),
              let representation = image.bestRepresentation(for: NSRect(x: 0, y: 0, width: width, height: height), context: nil, hints: nil),
              let bitmap = representation as? NSBitmapImageRep else {
            return [AttributedString("Preview unavailable")]
        }

        let scale = min(Double(width) / Double(max(bitmap.pixelsWide, 1)), Double(height * 2) / Double(max(bitmap.pixelsHigh, 1)))
        let outputWidth = max(1, Int(Double(bitmap.pixelsWide) * scale))
        let outputHeight = max(1, Int(Double(bitmap.pixelsHigh) * scale))
        var rows: [AttributedString] = []

        for y in stride(from: 0, to: outputHeight, by: 2) {
            var row = AttributedString()
            for x in 0..<outputWidth {
                let top = pixel(bitmap, x: x, y: y, outputWidth: outputWidth, outputHeight: outputHeight)
                let bottom = y + 1 < outputHeight ? pixel(bitmap, x: x, y: y + 1, outputWidth: outputWidth, outputHeight: outputHeight) : top
                var cell = AttributedString("▀")
                cell.foregroundColor = .trueColor(red: top.0, green: top.1, blue: top.2)
                cell.backgroundColor = .trueColor(red: bottom.0, green: bottom.1, blue: bottom.2)
                row.append(cell)
            }
            rows.append(row)
        }
        return rows
    }

    private static func pixel(_ bitmap: NSBitmapImageRep, x: Int, y: Int, outputWidth: Int, outputHeight: Int) -> (Int, Int, Int) {
        let sourceX = min(bitmap.pixelsWide - 1, x * bitmap.pixelsWide / outputWidth)
        let sourceY = min(bitmap.pixelsHigh - 1, y * bitmap.pixelsHigh / outputHeight)
        guard let color = bitmap.colorAt(x: sourceX, y: sourceY)?.usingColorSpace(.deviceRGB) else { return (0, 0, 0) }
        return (Int(color.redComponent * 255), Int(color.greenComponent * 255), Int(color.blueComponent * 255))
    }
}

enum NativePreviewRenderer {
    enum Terminal: Equatable {
        case kitty
        case iTerm2
        case ansi

        static var current: Terminal {
            if ProcessInfo.processInfo.environment["KITTY_WINDOW_ID"] != nil || ProcessInfo.processInfo.environment["TERM_PROGRAM"] == "WezTerm" {
                return .kitty
            }
            if ProcessInfo.processInfo.environment["TERM_PROGRAM"] == "iTerm.app" {
                return .iTerm2
            }
            return .ansi
        }
    }

    static func render(_ url: URL) {
        guard Terminal.current != .ansi, let data = try? Data(contentsOf: url) else { return }
        let base64 = data.base64EncodedString()
        let output: String
        switch Terminal.current {
        case .kitty:
            output = kitty(base64)
        case .iTerm2:
            output = "\u{001B}]1337;File=inline=1;width=34;height=16;preserveAspectRatio=1:\(base64)\u{0007}"
        case .ansi:
            return
        }
        FileHandle.standardOutput.write(Data("\u{001B}[4;40H\(output)".utf8))
    }

    private static func kitty(_ base64: String) -> String {
        let chunkSize = 4096
        var result = ""
        var index = base64.startIndex
        var first = true
        while index < base64.endIndex {
            let end = base64.index(index, offsetBy: chunkSize, limitedBy: base64.endIndex) ?? base64.endIndex
            let chunk = base64[index..<end]
            let more = end < base64.endIndex ? 1 : 0
            result += "\u{001B}_G\(first ? "a=T,f=100,c=34,r=16" : "m=\(more)");\(chunk)\u{001B}\\"
            first = false
            index = end
        }
        return result
    }
}

final class WallpaperState: ObservableObject {
    @Published var images: [WallpaperImage] = []
    @Published var selectedIndex = 0
    @Published var status = ""
    @Published var preview: [AttributedString] = []

    let catalog: ImageCatalog?
    private let service = WallpaperService()

    init() {
        catalog = try? ImageCatalog()
        refresh()
    }

    func refresh() {
        guard let catalog else {
            status = "Could not create ~/Documents/WallTaTui"
            return
        }
        do {
            images = try catalog.load()
            selectedIndex = min(selectedIndex, max(images.count - 1, 0))
            updatePreview()
            status = images.isEmpty ? "Place images in \(catalog.folder.path)" : ""
        } catch {
            status = error.localizedDescription
        }
    }

    func select(_ index: Int) {
        guard images.indices.contains(index) else { return }
        selectedIndex = index
        updatePreview()
    }

    func applySelected() {
        guard images.indices.contains(selectedIndex) else { return }
        switch service.apply(images[selectedIndex]) {
        case .success: status = "Set wallpaper: \(images[selectedIndex].name)"
        case .failure(let error): status = "Could not set wallpaper: \(error.localizedDescription)"
        }
    }

    private func updatePreview() {
        preview = images.indices.contains(selectedIndex) ? PreviewRenderer.render(images[selectedIndex].url) : []
    }
}

struct WallpaperView: View {
    @ObservedObject var state: WallpaperState

    var body: some View {
        VStack(spacing: 1) {
            Text("WallTaTUI - Documents/WallTaTui").bold()
            HStack(spacing: 2) {
                ScrollView {
                    VStack {
                        ForEach(Array(state.images.enumerated()), id: \.element.id) { index, image in
                            Button(action: { state.applySelected() }, hover: { state.select(index) }) {
                                Text("\(index == state.selectedIndex ? "> " : "  ")\(image.name)")
                                    .foregroundColor(index == state.selectedIndex ? .cyan : .default)
                            }
                        }
                    }
                }
                VStack {
                    if state.preview.isEmpty {
                        Text("No images found")
                    } else {
                        ForEach(Array(state.preview.enumerated()), id: \.offset) { _, line in Text(line) }
                    }
                    Spacer()
                }
            }
            Text(state.status).foregroundColor(.yellow)
            Text("↑/↓ navigate  Enter set  r refresh  q/Esc quit").foregroundColor(.gray)
        }
        .padding()
        .border()
    }
}

let state = WallpaperState()
Application(rootView: WallpaperView(state: state), keyHandler: { character in
    switch character {
    case "q", "\u{1B}": return true
    case "r": state.refresh()
    default: break
    }
    return false
}, renderHandler: {
    guard state.images.indices.contains(state.selectedIndex) else { return }
    NativePreviewRenderer.render(state.images[state.selectedIndex].url)
}).start()
