package app

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/production"
)

func TestDramaCatalogAcceptsRequiredReference(t *testing.T) {
	svc, fake := newDramaTestService(t)
	video := dramaVideoFixture()
	video.References.MinImages = 1
	video.Operations = []string{"reference_to_video", "image_to_video"}
	video.DefaultOperation = "reference_to_video"
	setDramaVideoCapability(t, svc, fake, video)
	if issue := svc.dramaChoiceIssue(nil, fakeDramaModels.Video, "video"); issue != "" {
		t.Fatalf("reference model excluded from catalog: %s", issue)
	}
	profile, err := svc.dramaVideoProfile(fakeDramaModels.Video)
	if err != nil {
		t.Fatalf("profile: %+v, error: %v", profile, err)
	}
	if operation, _ := dramaSegmentOperation(DramaSettings{}, profile); operation != "image_to_video" {
		t.Fatalf("continuity operation = %s", operation)
	}
	config := &ModelCapabilityConfig{Version: 1, Video: &video}
	spec, err := CapabilitySpecFromModelCapabilityConfig(config, "video")
	if err != nil {
		t.Fatal(err)
	}
	if MatchCapability(spec, *dramaModelIntent("video")).Matched {
		t.Fatal("actual empty-input requests must still require a reference")
	}
	project := createTestDrama(t, svc, DramaReviewSample).Project.ID
	runDramaTicks(t, svc, project, 24)
	requests := dramaVideoRequests(fake)
	if len(requests) < 2 {
		t.Fatalf("expected opening and continuation requests, got %d", len(requests))
	}
	continuations := 0
	for _, request := range requests {
		raw, err := json.Marshal(request.Input)
		if err != nil {
			t.Fatal(err)
		}
		var input canvasGenerationInput
		if err := json.Unmarshal(raw, &input); err != nil {
			t.Fatal(err)
		}
		operation := metadataString(input.Metadata, "videoEditOperation")
		if operation == "image_to_video" {
			continuations++
			if len(input.ReferenceImages) == 0 || input.ReferenceImages[0].Role != "first_frame" || metadataString(input.Metadata, "videoStartFrameNodeId") != "first-frame" {
				t.Fatalf("continuation must send only the real first frame: %+v", input)
			}
			segmentID := metadataString(input.Metadata, "shotId")
			var segment, previous model.DramaSegment
			if err := fake.db.First(&segment, "id = ?", segmentID).Error; err != nil {
				t.Fatal(err)
			}
			if err := fake.db.First(&previous, "episode_id = ? AND segment_index = ?", segment.EpisodeID, segment.SegmentIndex-1).Error; err != nil {
				t.Fatal(err)
			}
			if input.ReferenceImages[0].StorageKey != "resource:"+previous.TailFrameResourceID {
				t.Fatal("continuation did not use preceding segment's actual tail resource")
			}
		} else if operation != "reference_to_video" {
			t.Fatalf("video operation lost in task input: %+v", input.Metadata)
		}
		if err := validateVideoTask(&video, input); err != nil {
			t.Fatalf("actual short-drama input rejected: %v", err)
		}
	}
	if continuations == 0 {
		t.Fatal("no first-frame continuation was submitted")
	}
}

func TestDramaCatalogAcceptsPureImageToVideoModel(t *testing.T) {
	svc, fake := newDramaTestService(t)
	video := dramaVideoFixture()
	video.Operations, video.DefaultOperation = []string{"image_to_video"}, "image_to_video"
	video.References.MinImages, video.References.MaxImages = 1, 1
	setDramaVideoCapability(t, svc, fake, video)
	if issue := svc.dramaChoiceIssue(nil, fakeDramaModels.Video, "video"); issue != "" {
		t.Fatalf("pure image-to-video model excluded from the short-drama catalog: %s", issue)
	}
	option := svc.dramaModelOption(fakeDramaModels.Video, "video", "图生视频", "")
	if !option.TailFrameChain || !slices.Contains(option.VideoRatios, "9:16") {
		t.Fatalf("image-to-video model did not keep tail-frame continuity: %+v", option)
	}
}

func TestDramaCatalogKeepsFirstLastFrameModelSelectable(t *testing.T) {
	svc, fake := newDramaTestService(t)
	video := dramaVideoFixture()
	video.Operations, video.DefaultOperation = []string{"image_to_video"}, "image_to_video"
	video.References.MinImages, video.References.MaxImages = 2, 2
	setDramaVideoCapability(t, svc, fake, video)
	if issue := svc.dramaChoiceIssue(nil, fakeDramaModels.Video, "video"); issue != "" {
		t.Fatalf("first/last-frame model excluded before segment references are assembled: %s", issue)
	}
}

func TestDramaCatalogDoesNotReportReferenceOnlyVideoAsTailFrameCapable(t *testing.T) {
	svc, fake := newDramaTestService(t)
	video := dramaVideoFixture()
	video.Operations, video.DefaultOperation = []string{"reference_to_video"}, "reference_to_video"
	video.References.MinImages, video.References.MaxImages = 2, 9
	setDramaVideoCapability(t, svc, fake, video)
	option := svc.dramaModelOption(fakeDramaModels.Video, "video", "参考生视频", "")
	if option.TailFrameChain {
		t.Fatalf("reference-only video must not claim strict tail-frame continuation: %+v", option)
	}
	settings := DramaSettings{
		Settings:        production.Settings{AspectRatio: "9:16"},
		VideoContinuity: DramaContinuityTailFrame,
	}
	if picked, ok := preferredDramaOption([]DramaModelOption{option}, settings); ok {
		t.Fatalf("reference-only video must not be selected for tail-frame mode: %+v", picked)
	}
	settings.VideoContinuity = DramaContinuityParallel
	if picked, ok := preferredDramaOption([]DramaModelOption{option}, settings); !ok || picked.Choice.ChannelID != fakeDramaModels.Video.ChannelID {
		t.Fatalf("reference-only video must remain available for parallel mode: %+v %v", picked, ok)
	}
}

func TestDramaCatalogExcludesVideoProcessingOnlyModel(t *testing.T) {
	svc, fake := newDramaTestService(t)
	video := dramaVideoFixture()
	video.Operations, video.DefaultOperation = []string{"video_to_video"}, "video_to_video"
	video.References.MinImages, video.References.MaxImages = 0, 0
	video.References.MinVideos, video.References.MaxVideos = 1, 1
	setDramaVideoCapability(t, svc, fake, video)
	if issue := svc.dramaChoiceIssue(nil, fakeDramaModels.Video, "video"); !strings.Contains(issue, "纯视频处理模型") {
		t.Fatalf("video-to-video model must not be offered as a drama segment model: %q", issue)
	}
}

// 强制参考图的模型遇到发不出参考图的剧情段：预演写明原因，不提交注定被准入拒收的视频任务。
func TestDramaReferenceOnlyModelRefusesSegmentWithoutImages(t *testing.T) {
	svc, fake := newDramaTestService(t)
	video := dramaVideoFixture()
	video.References.MinImages = 1
	video.Operations = []string{"reference_to_video", "image_to_video"}
	video.DefaultOperation = "reference_to_video"
	setDramaVideoCapability(t, svc, fake, video)
	// 参考图全部生成失败：开场段没有可发送的参考图。
	fake.fail = func(req CreateTaskRequest) bool { return req.Type == "canvas_image" }
	project := createTestDrama(t, svc, DramaReviewAuto).Project.ID
	runDramaTicks(t, svc, project, 24)
	if got := len(dramaVideoRequests(fake)); got != 0 {
		t.Fatalf("segments without reference images must not be submitted: %d requests", got)
	}
	summary, err := svc.DramaSummary("usr-drama", project)
	if err != nil {
		t.Fatal(err)
	}
	segments, _ := svc.repo.DramaSegments(summary.Episodes[0].ID)
	if len(segments) == 0 || segments[0].VideoStatus != model.DramaMediaFailed || !strings.Contains(segments[0].VideoError, "至少需要 1 张参考图") {
		t.Fatalf("the segment must fail with the reference requirement: %+v", segments)
	}
}

// 默认视频模型优先选不强制参考图的；只有强制参考图的模型时才选它。
func TestPreferredDramaOptionAvoidsReferenceOnlyModels(t *testing.T) {
	settings := DramaSettings{Settings: production.Settings{AspectRatio: "9:16"}, VideoContinuity: DramaContinuityTailFrame}
	referenceOnly := DramaModelOption{Capability: "video", Choice: DramaModelChoice{ChannelID: "reference-only"}, MinReferenceImages: 1, VideoRatios: []string{"9:16"}}
	textCapable := DramaModelOption{Capability: "video", Choice: DramaModelChoice{ChannelID: "text-capable"}, TailFrameChain: true, VideoRatios: []string{"9:16"}}
	if option, ok := preferredDramaOption([]DramaModelOption{referenceOnly, textCapable}, settings); !ok || option.Choice.ChannelID != "text-capable" {
		t.Fatalf("default must skip reference-only models when another fits: %+v", option)
	}
	if option, ok := preferredDramaOption([]DramaModelOption{referenceOnly}, settings); ok {
		t.Fatalf("reference-only model must not become the tail-frame default: %+v", option)
	}
}

func TestDramaReferenceOnlyContinuationDoesNotForceFirstFrame(t *testing.T) {
	svc, fake := newDramaTestService(t)
	video := dramaVideoFixture()
	video.Operations = []string{"reference_to_video"}
	video.DefaultOperation = "reference_to_video"
	video.References.MinImages = 1
	video.References.MaxImages = 9
	setDramaVideoCapability(t, svc, fake, video)
	settings := DramaSettings{Models: fakeDramaModels, VideoContinuity: DramaContinuityTailFrame}
	settings.AspectRatio = "9:16"
	casts := map[string]model.DramaCast{
		"hero": {
			ID: "hero", Name: "主角", Kind: "character", Appearance: "黑衣短发",
			ImageStatus: model.DramaMediaReady, ImageResourceID: fake.resource("usr-drama", "image", "image/png"),
		},
	}
	draft := dramaSegmentDraft{view: DramaSegmentView{
		DurationMs: 5000,
		Request: DramaSegmentRequest{References: []DramaSegmentReference{
			{Label: "参考图1", CastID: "hero", Name: "主角"},
		}},
	}}
	previous := &model.DramaSegment{
		VideoStatus:         model.DramaMediaReady,
		VideoResourceID:     fake.resource("usr-drama", "video", "video/mp4"),
		TailFrameResourceID: fake.resource("usr-drama", "image", "image/png"),
	}
	request, refs, _, err := svc.prepareDramaSegment(settings, draft, model.DramaSegment{VideoPrompt: "@参考图1缓慢回头。"}, previous, casts)
	if err != nil {
		t.Fatalf("reference-only continuation must remain dispatchable: %v", err)
	}
	if request.Operation != "reference_to_video" || request.FirstFramePending || request.FirstFrameResourceID != "" {
		t.Fatalf("continuation operation = %q firstPending=%v first=%q", request.Operation, request.FirstFramePending, request.FirstFrameResourceID)
	}
	if len(refs) != 1 || refs[0].(map[string]any)["id"] != "cast:hero" {
		t.Fatalf("reference media = %+v", refs)
	}
}
