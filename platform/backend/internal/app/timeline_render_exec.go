package app

import (
	"fmt"
	"path/filepath"
	"strings"
)

// renderSegmentChunkSize bounds how many 4K source decoders one ffmpeg process
// may retain at once. Production measurements showed eight clips could approach
// the 640 MiB cgroup limit, while four clips leave enough headroom for filters.
const renderSegmentChunkSize = 4

type timelineRenderChunk struct {
	Plan       renderPlan
	OutputPath string
}

func buildTimelineRenderChunks(plan renderPlan, workDir string) []timelineRenderChunk {
	if len(plan.Segments) == 0 {
		return nil
	}
	size := renderSegmentChunkSize
	chunks := make([]timelineRenderChunk, 0, (len(plan.Segments)+size-1)/size)
	for start := 0; start < len(plan.Segments); start += size {
		end := min(start+size, len(plan.Segments))
		chunkPlan := plan
		chunkPlan.Segments = plan.Segments[start:end]
		// Audio overlays span the complete timeline and must be mixed once after concat.
		chunkPlan.AudioOverlays = nil
		chunks = append(chunks, timelineRenderChunk{
			Plan:       chunkPlan,
			OutputPath: filepath.Join(workDir, fmt.Sprintf("render-chunk-%03d.mp4", len(chunks))),
		})
	}
	return chunks
}

func buildTimelineConcatList(chunks []timelineRenderChunk) string {
	var list strings.Builder
	for _, chunk := range chunks {
		fmt.Fprintf(&list, "file '%s'\n", filepath.Base(chunk.OutputPath))
	}
	return list.String()
}

// buildTimelineConcatArgs joins normalized chunks using packet copy. Audio
// overlays, when present, are added in this low-memory pass; video stays copied.
func buildTimelineConcatArgs(plan renderPlan, listPath string, target string) []string {
	args := []string{
		"-nostdin", "-y", "-hide_banner", "-loglevel", "error",
		"-threads", "1",
		"-f", "concat", "-safe", "0", "-i", listPath,
	}
	overlays := make([]renderSegment, 0, len(plan.AudioOverlays))
	for _, overlay := range plan.AudioOverlays {
		if overlay.Source == nil {
			continue
		}
		args = append(args, "-threads", "1")
		if overlay.Clip.SourceStartMs > 0 {
			args = append(args, "-ss", fmt.Sprintf("%.3f", float64(overlay.Clip.SourceStartMs)/1000))
		}
		args = append(args, "-t", fmt.Sprintf("%.3f", float64(overlay.DurationMs)/1000), "-i", overlay.Source.Path)
		overlays = append(overlays, overlay)
	}

	if len(overlays) == 0 {
		args = append(args, "-map", "0:v:0", "-map", "0:a:0", "-c", "copy")
	} else {
		filters := []string{fmt.Sprintf(
			"[0:a]aformat=sample_fmts=fltp:sample_rates=%d:channel_layouts=stereo[abase]",
			renderSampleRate,
		)}
		var mixInputs strings.Builder
		mixInputs.WriteString("[abase]")
		for i, overlay := range overlays {
			volume := 1.0
			if overlay.Clip.Volume > 0 {
				volume = overlay.Clip.Volume
			}
			delay := max(overlay.Clip.StartMs, 0)
			label := fmt.Sprintf("overlay%d", i)
			filters = append(filters, fmt.Sprintf(
				"[%d:a]aformat=sample_fmts=fltp:sample_rates=%d:channel_layouts=stereo,volume=%.3f,adelay=%d|%d[%s]",
				i+1, renderSampleRate, volume, delay, delay, label,
			))
			fmt.Fprintf(&mixInputs, "[%s]", label)
		}
		filters = append(filters, fmt.Sprintf(
			"%samix=inputs=%d:duration=first:dropout_transition=0,volume=%d[aout]",
			mixInputs.String(), len(overlays)+1, len(overlays)+1,
		))
		args = append(args,
			"-filter_complex", strings.Join(filters, ";"),
			"-map", "0:v:0", "-map", "[aout]",
			"-c:v", "copy", "-c:a", "aac", "-b:a", "128k",
		)
	}

	args = append(args,
		"-map_metadata", "-1",
		"-metadata", "AIGC="+renderAIGCJSON(plan),
		"-metadata", "comment="+renderAIGCComment,
		"-movflags", "+faststart+use_metadata_tags",
		"-threads", "1",
		"-t", fmt.Sprintf("%.3f", planTotalSeconds(plan)),
		target,
	)
	return args
}
