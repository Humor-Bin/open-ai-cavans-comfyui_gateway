package app

import (
	"strings"
	"testing"
)

func TestBuildTimelineRenderChunksBoundsInputsAndMovesOverlaysToConcat(t *testing.T) {
	segments := make([]renderSegment, 0, 30)
	for i := range 30 {
		segments = append(segments, renderSegment{
			Kind:       "video",
			DurationMs: int64(i+1) * 1000,
			Source:     &renderSource{Path: "source.mp4", HasAudio: true},
		})
	}
	plan := renderPlan{
		Segments:      segments,
		AudioOverlays: []renderSegment{{Kind: "audio", DurationMs: 1000, Source: &renderSource{Path: "voice.mp3"}}},
		Width:         1080,
		Height:        1920,
	}
	chunks := buildTimelineRenderChunks(plan, "/work")
	if len(chunks) != 8 {
		t.Fatalf("chunks = %d, want 8", len(chunks))
	}
	for i, want := range []int{4, 4, 4, 4, 4, 4, 4, 2} {
		if got := len(chunks[i].Plan.Segments); got != want {
			t.Fatalf("chunk %d segments = %d, want %d", i, got, want)
		}
		if len(chunks[i].Plan.AudioOverlays) != 0 {
			t.Fatalf("chunk %d must defer audio overlays to final concat", i)
		}
	}
	list := buildTimelineConcatList(chunks)
	for i := range chunks {
		name := "render-chunk-00" + string(rune('0'+i)) + ".mp4"
		if !strings.Contains(list, name) {
			t.Fatalf("concat list missing %s: %s", name, list)
		}
	}
}

func TestBuildTimelineConcatArgsCopiesVideoAndMixesOverlays(t *testing.T) {
	plan := renderPlan{
		Segments:      []renderSegment{{Kind: "video", DurationMs: 3000, Source: &renderSource{Path: "source.mp4", HasAudio: true}}},
		AudioOverlays: []renderSegment{{Kind: "audio", DurationMs: 2000, Clip: renderClip{StartMs: 1000, Volume: 0.8}, Source: &renderSource{Path: "voice.mp3"}}},
	}
	joined := strings.Join(buildTimelineConcatArgs(plan, "render-concat.txt", "render-output.mp4"), " ")
	for _, want := range []string{
		"-f concat -safe 0 -i render-concat.txt",
		"[0:a]aformat=",
		"adelay=1000|1000",
		"amix=inputs=2",
		"-c:v copy",
		"-c:a aac",
		"render-output.mp4",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("concat args missing %q: %s", want, joined)
		}
	}

	noOverlay := strings.Join(buildTimelineConcatArgs(renderPlan{Segments: plan.Segments}, "list.txt", "out.mp4"), " ")
	if !strings.Contains(noOverlay, "-map 0:v:0 -map 0:a:0 -c copy") || strings.Contains(noOverlay, "-filter_complex") {
		t.Fatalf("no-overlay concat must use packet copy without audio filter: %s", noOverlay)
	}
}
