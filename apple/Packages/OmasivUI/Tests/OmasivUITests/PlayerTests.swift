import AVFoundation
import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

func episode(
    _ id: String, seconds: Int64 = 1000, url: String = "http://cdn.example/a.mp3", type: String = "audio/mpeg"
) -> ReaderItem {
    post(
        id, title: "Episode \(id)", image: "https://a.example/post.png",
        enclosure: ReaderEnclosure(url: url, type: type, seconds: seconds, image: "", chapters: ""))
}

@MainActor
final class FakePlayback: PlaybackEngine {
    var picture: AVPlayer? { nil }
    var onState: (PlaybackState) -> Void = { _ in }
    var onTime: (Double, Double?) -> Void = { _, _ in }
    var onEnd: () -> Void = {}
    var onFailure: (String) -> Void = { _ in }
    var onSpeed: (Double) -> Void = { _ in }
    private(set) var asked: [String] = []

    func load(_ file: URL, at seconds: Double) { asked.append("load \(file.absoluteString) \(Int(seconds))") }
    func play(speed: Double) {
        asked.append("play \(speed)")
        onState(.playing)
    }
    func pause() {
        asked.append("pause")
        onState(.paused)
    }
    func seek(_ seconds: Double) { asked.append("seek \(Int(seconds))") }
    func unload() { asked.append("unload") }
    func setVolume(_ volume: Float) { asked.append("volume \(volume)") }
}

@Suite("The player")
@MainActor
struct PlayerTests {
    private final class Played { var posts: [String] = [] }
    private let engine = FakePlayback()
    private let played = Played()
    private let file = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        .appendingPathComponent("player.json")

    private func player() -> EpisodePlayer {
        EpisodePlayer(file: file, engine: engine) { [played] in played.posts.append($0.id) }
    }
    private func make(_ id: String) throws -> Episode { try #require(Episode(episode(id), feed: "Show")) }

    @Test func audioAndVideoAreEpisodes() throws {
        let one = try make("1")
        #expect(one.file.absoluteString == "https://cdn.example/a.mp3" && one.show == "Show" && one.seconds == 1000)
        #expect(one.cover?.lastPathComponent == "post.png", "an episode without a cover has the post's picture")
        #expect(Episode(post("1"), feed: "") == nil && Episode(episode("1", url: "nope"), feed: "") == nil)
        let video = episode("1", url: "https://a.example/v.mp4", type: "video/mp4")
        let film = try #require(Episode(video, feed: ""))
        #expect(film.isVideo && film.file.lastPathComponent == "v.mp4" && !one.isVideo)
        #expect(PostRow(episode("1"), feed: "").episode == "17 min" && PostRow(post("1"), feed: "").episode == nil)
    }

    @Test func anEpisodeGoesOnFromItsPlace() throws {
        let (one, two) = (try make("1"), try make("2"))
        let first = player()
        first.play(one)
        #expect(first.isPlaying && first.length == 1000)
        engine.onTime(200, 990)
        #expect(first.length == 990, "the file knows its length better than the feed")
        first.skip(EpisodePlayer.forward)
        first.skip(-EpisodePlayer.back)
        first.setSpeed(1.25)
        let asked = engine.asked.count
        engine.onSpeed(1.5)
        #expect(first.speed == 1.5 && engine.asked.count == asked, "a speed from Apple's player is kept, not sent back")
        first.play(two)
        first.pause()
        #expect(!first.isPlaying && first.isCurrent(two))

        // After the app was closed.
        let later = player()
        #expect(later.episode == nil && later.speed == 1.5)
        later.play(one)
        #expect(later.time == 215)
        #expect(Array(engine.asked.suffix(2)) == ["load https://cdn.example/a.mp3 215", "play 1.5"])
        later.seek(5000)
        #expect(later.time == 1000, "not after its end")
        later.close()
        #expect(later.episode == nil && !later.isPlaying && engine.asked.last == "unload")
    }

    @Test func itIsReadWhenMostOfItWasPlayed() throws {
        let player = player()
        player.play(try make("1"))
        engine.onTime(500, 1000)
        #expect(played.posts.isEmpty)
        engine.onTime(900, 1000)
        engine.onTime(950, 1000)
        engine.onEnd()
        #expect(played.posts == ["1"], "once")
        #expect(!player.isPlaying && player.time == 0 && player.memory.places.isEmpty)
    }

    @Test func theQueueGoesOnByItself() throws {
        let (one, two, three) = (try make("1"), try make("2"), try make("3"))
        let player = player()
        player.play(one)
        for next in [one, two, two, three] { player.addToQueue(next) }
        #expect(player.queue.map(\.id) == ["2", "3"])
        player.removeFromQueue(three)
        engine.onEnd()
        #expect(player.isCurrent(two) && player.isPlaying && player.queue.isEmpty)
        player.next()
        #expect(player.isCurrent(two))
    }

    @Test func chaptersLoadForTheEpisodeThatPlays() async throws {
        let marks = [ReaderChapter(start: 0, title: "Intro"), ReaderChapter(start: 300, title: "Maps")]
        let player = EpisodePlayer(file: file, engine: engine, chapters: { $0.id == "1" ? marks : [] }) { _ in }
        let one = try make("1")
        #expect(one.chapters == nil, "this feed names no chapters file")
        player.play(one)
        #expect(player.chapters.isEmpty, "they load after it starts")
        await Task.yield()
        try await Task.sleep(for: .milliseconds(20))
        #expect(player.chapters == marks)
        #expect(player.chapter == 0 && player.chapterLength(0) == 300 && player.chapterLength(1) == 700)
        engine.onTime(301, 1000)
        #expect(player.chapter == 1)
        player.pause()
        player.playChapter(0)
        #expect(player.time == 0 && player.isPlaying && engine.asked.suffix(2) == ["seek 0", "play 1.0"])
        player.play(try make("2"))
        #expect(player.chapters.isEmpty, "another episode does not keep them")
        player.close()
        #expect(player.chapter == nil && player.chapterLength(0) == nil)
    }

    @Test func aSwipeOfAThirdClosesThePhonesPill() {
        #expect(SwipeToClose.closes(-120, width: 300))
        #expect(!SwipeToClose.closes(-90, width: 300) && !SwipeToClose.closes(200, width: 300))
        #expect(!SwipeToClose.closes(-120, width: 0))
    }

    @Test func theBarHasAPartForEachChapter() {
        let marks = [0.0, 250, 750].map { ReaderChapter(start: $0, title: "") }
        #expect(Scrubber.parts([], 1000, 100) == [100])
        #expect(Scrubber.parts(marks, 0, 100) == [100], "no length, no parts")
        #expect(Scrubber.parts(marks, 1000, 100) == [23, 48, 23])
        #expect(Scrubber.parts(marks + [ReaderChapter(start: 5000, title: "")], 1000, 100).count == 3, "past the end")
        #expect(PlayTime.chapter(45) == "45s" && PlayTime.chapter(359) == "6m" && PlayTime.chapter(91) == "2m")
    }

    @Test func theSleepTimerCountsWhilePlayingFadesAndPauses() throws {
        let player = player()
        player.play(try make("1"))
        player.setSleep(.after(60))
        player.tick(30)
        #expect(player.sleep == .after(30) && !engine.asked.contains { $0.hasPrefix("volume 0") })
        player.pause()
        player.tick(25)
        #expect(player.sleep == .after(30), "a pause stops the count")
        player.play()
        player.tick(25)
        #expect(player.sleep == .after(5) && engine.asked.last == "volume 0.5", "the last seconds fade")
        player.tick(10)
        #expect(player.sleep == nil && !player.isPlaying && player.episode != nil, "it pauses and keeps the episode")
        #expect(engine.asked.suffix(2) == ["pause", "volume 1.0"], "the sound is as loud as before for the next play")
    }

    @Test func theSleepTimerCanStopAtTheEndOfTheEpisode() throws {
        let (one, two) = (try make("1"), try make("2"))
        let player = player()
        player.play(one)
        player.addToQueue(two)
        player.setSleep(.endOfEpisode)
        player.tick(3600)
        #expect(player.isPlaying, "time does not count")
        engine.onEnd()
        #expect(player.isCurrent(one) && !player.isPlaying && player.queue.map(\.id) == ["2"] && player.sleep == nil)
        player.setSleep(.after(600))
        player.setSleep(nil)
        #expect(player.sleep == nil && engine.asked.last == "volume 1.0")
        player.setSleep(.after(600))
        player.close()
        #expect(player.sleep == nil)
    }

    @Test func theSleepTimerSaysItsMinutes() {
        #expect(PlayTime.sleep(nil) == nil && PlayTime.sleep(.endOfEpisode) == nil)
        #expect(PlayTime.sleep(.after(900)) == "15m" && PlayTime.sleep(.after(61)) == "2m" && PlayTime.sleep(.after(1)) == "1m")
        #expect(PlayTime.sleepWords(nil) == "Sleep timer: off")
        #expect(PlayTime.sleepWords(.endOfEpisode) == "Sleep timer: end of episode")
        #expect(PlayTime.sleepWords(.after(599)) == "Sleep timer: 10 minutes left")
    }

    @Test func aFailureSaysSoAndCanBeTriedAgain() throws {
        let player = player()
        player.play(try make("1"))
        engine.onTime(300, 1000)
        engine.onFailure("No network")
        engine.onState(.waiting)
        #expect(player.problem == "No network" && !player.isPlaying && player.episode != nil)
        player.toggle()
        #expect(player.problem == nil && player.isPlaying && player.time == 300)
        #expect(engine.asked.filter { $0.hasPrefix("load") }.count == 2)
    }

    @Test func fewPlacesAreKept() throws {
        var memory = PlayerMemory()
        let start = Date(timeIntervalSince1970: 0)
        for n in 0..<70 {
            memory.keep(100, of: 1000, in: try make("\(n)"), now: start.addingTimeInterval(Double(n)))
        }
        #expect(memory.places.count == PlayerMemory.most)
        #expect(try memory.place(make("9")) == 0 && memory.place(make("10")) == 100)
        for seconds in [5.0, 990] {
            memory.keep(seconds, of: 1000, in: try make("50"))
            #expect(try memory.place(make("50")) == 0, "nothing to go back to")
        }
        memory.keep(400, of: 0, in: try make("50"))
        #expect(try memory.place(make("50")) == 400, "a length that is not known")
    }

    @Test func timesAreShort() {
        #expect(PlayTime.clock(760) == "12:40" && PlayTime.clock(3847) == "1:04:07" && PlayTime.clock(.nan) == "0:00")
        #expect(PlayTime.length(3847) == "64 min" && PlayTime.length(20) == "1 min" && PlayTime.length(0).isEmpty)
    }

    @Test func anOpenEpisodeStaysUnreadUntilItWasPlayed() async throws {
        let fake = FakeReader()
        await fake.set { ($0.sources, $0.kept) = ([feed("a")], [episode("1")]) }
        let model = await Device(reader: fake).launch()
        await model.reader.show(.everything)
        #expect(model.player.episode == nil && model.reader.posts?.first?.enclosure.seconds == 1000)
    }
}

@Suite struct YouTubeTests {
    @Test(arguments: [
        ("https://www.youtube.com/watch?v=abc123XYZ_-&t=4", "abc123XYZ_-"),
        ("https://youtu.be/abc123XYZ_-", "abc123XYZ_-"),
        ("https://m.youtube.com/shorts/abc123XYZ_-", "abc123XYZ_-"),
        ("https://www.youtube-nocookie.com/embed/abc123XYZ_-", "abc123XYZ_-"),
    ])
    func aVideoLinkIsRead(_ link: String, _ id: String) {
        #expect(YouTube.videoID(URL(string: link)) == id)
    }

    @Test(arguments: [
        "https://www.youtube.com/channel/UC123", "https://www.youtube.com/watch?v=short", "https://vimeo.com/1",
        "javascript://youtu.be/abc123XYZ_-", "https://youtu.be/abc123XYZ_-x",
    ])
    func otherLinksAreNot(_ link: String) {
        #expect(YouTube.videoID(URL(string: link)) == nil)
    }

    @Test func thePlayerKeepsNoCookies() {
        #expect(YouTube.player("abc123XYZ_-")?.host == "www.youtube-nocookie.com")
    }
}
