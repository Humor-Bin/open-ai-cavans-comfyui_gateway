package comfygateway

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestRepositoryComfyWorkflowsBindMultimodalH3Inputs(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}

	t.Run("first and last frame", func(t *testing.T) {
		workflow, err := registry.Get("h3-i2v-first-last")
		if err != nil {
			t.Fatal(err)
		}
		graph, err := Bind(workflow, BindValues{
			Prompt: "人物从门外走到桌前，镜头缓慢推进",
			Images: []MediaValue{
				{Name: "first.png", Role: "first_frame", Order: 0},
				{Name: "last.png", Role: "last_frame", Order: 0},
			},
		})
		if err != nil {
			t.Fatalf("Bind: %v", err)
		}
		inputs := mustGraphNode(t, graph, "105:104")["inputs"].(map[string]any)
		if got := graphLinkNode(inputs["first_frame"]); got != "114" {
			t.Fatalf("first_frame node = %q, want 114", got)
		}
		if got := graphLinkNode(inputs["last_frame"]); got == "" {
			t.Fatal("last_frame input is not connected")
		}
	})

	t.Run("reference audio", func(t *testing.T) {
		workflow, err := registry.Get("h3-r2v-audio")
		if err != nil {
			t.Fatal(err)
		}
		graph, err := Bind(workflow, BindValues{
			Prompt: "参考角色声音说出这句台词",
			Images: []MediaValue{{Name: "hero.png", Role: "reference_image", Order: 0}},
			Audios: []MediaValue{{Name: "voice.wav", Role: "reference_audio", Order: 0}},
		})
		if err != nil {
			t.Fatalf("Bind: %v", err)
		}
		inputs := mustGraphNode(t, graph, "136")["inputs"].(map[string]any)
		if got := graphLinkNode(inputs["ref_audios.ref_audio_0"]); got == "" {
			t.Fatal("standalone reference audio is not connected")
		}
	})

	t.Run("four references prune five optional images", func(t *testing.T) {
		workflow, err := registry.Get("h3-r2v-audio")
		if err != nil {
			t.Fatal(err)
		}
		images := []MediaValue{}
		for index := 0; index < 4; index++ {
			images = append(images, MediaValue{Name: fmt.Sprintf("reference-%d.png", index+1), Role: "reference_image", Order: index})
		}
		graph, err := Bind(workflow, BindValues{
			Prompt: "使用四张参考图生成视频",
			Images: images,
			Audios: []MediaValue{{Name: "voice.wav", Role: "reference_audio", Order: 0}},
		})
		if err != nil {
			t.Fatalf("Bind: %v", err)
		}
		inputs := mustGraphNode(t, graph, "136")["inputs"].(map[string]any)
		for index, node := range []string{"137", "160", "161", "162"} {
			if got := graphLinkNode(inputs[fmt.Sprintf("ref_images.ref_image_%d", index)]); got != node {
				t.Fatalf("reference %d node = %q, want %s", index+1, got, node)
			}
		}
		for index := 4; index < 9; index++ {
			if _, exists := inputs[fmt.Sprintf("ref_images.ref_image_%d", index)]; exists {
				t.Fatalf("reference %d should be pruned", index+1)
			}
			if _, exists := graph[fmt.Sprintf("%d", 159+index)]; exists {
				t.Fatalf("optional image node for reference %d should be pruned", index+1)
			}
		}
	})

	t.Run("reference audio is optional", func(t *testing.T) {
		workflow, err := registry.Get("h3-r2v-audio")
		if err != nil {
			t.Fatal(err)
		}
		graph, err := Bind(workflow, BindValues{
			Prompt: "使用角色参考图生成带声音的视频",
			Images: []MediaValue{{Name: "hero.png", Role: "reference_image", Order: 0}},
		})
		if err != nil {
			t.Fatalf("Bind without optional reference audio: %v", err)
		}
		if _, exists := graph["152"]; exists {
			t.Fatal("unbound LoadAudio was not pruned")
		}
		inputs := mustGraphNode(t, graph, "136")["inputs"].(map[string]any)
		if _, exists := inputs["ref_audios.ref_audio_0"]; exists {
			t.Fatal("unbound reference audio link was not pruned")
		}
		if _, exists := inputs["audio_vae"]; !exists {
			t.Fatal("native H3 audio generation must remain enabled")
		}
	})

	t.Run("multimodal references", func(t *testing.T) {
		workflow, err := registry.Get("h3-r2v-multimodal")
		if err != nil {
			t.Fatal(err)
		}
		graph, err := Bind(workflow, BindValues{
			Prompt: "保持参考角色、参考视频动作和参考音色",
			Images: []MediaValue{{Name: "hero.png", Role: "reference_image", Order: 0}},
			Videos: []MediaValue{{Name: "motion.mp4", Role: "reference_video", Order: 0}},
			Audios: []MediaValue{{Name: "voice.wav", Role: "reference_audio", Order: 0}},
		})
		if err != nil {
			t.Fatalf("Bind: %v", err)
		}
		videoInputs := mustGraphNode(t, graph, "150")["inputs"].(map[string]any)
		if videoInputs["file"] != "motion.mp4" {
			t.Fatalf("LoadVideo.file = %#v", videoInputs["file"])
		}
		audioInputs := mustGraphNode(t, graph, "152")["inputs"].(map[string]any)
		if audioInputs["audio"] != "voice.wav" {
			t.Fatalf("LoadAudio.audio = %#v", audioInputs["audio"])
		}
		h3Inputs := mustGraphNode(t, graph, "136")["inputs"].(map[string]any)
		for _, input := range []string{"ref_videos.ref_video_0", "ref_video_audios.ref_video_audio_0", "ref_audios.ref_audio_0"} {
			if got := graphLinkNode(h3Inputs[input]); got == "" {
				t.Fatalf("H3 input %s is not connected", input)
			}
		}
	})

	t.Run("multimodal reference audio is optional", func(t *testing.T) {
		workflow, err := registry.Get("h3-r2v-multimodal")
		if err != nil {
			t.Fatal(err)
		}
		graph, err := Bind(workflow, BindValues{
			Prompt: "保持参考角色和参考视频动作，生成原生音轨",
			Images: []MediaValue{{Name: "hero.png", Role: "reference_image", Order: 0}},
			Videos: []MediaValue{{Name: "motion.mp4", Role: "reference_video", Order: 0}},
		})
		if err != nil {
			t.Fatalf("Bind without optional reference audio: %v", err)
		}
		if _, exists := graph["152"]; exists {
			t.Fatal("unbound multimodal LoadAudio was not pruned")
		}
		inputs := mustGraphNode(t, graph, "136")["inputs"].(map[string]any)
		if _, exists := inputs["ref_audios.ref_audio_0"]; exists {
			t.Fatal("unbound multimodal audio link was not pruned")
		}
		if graphLinkNode(inputs["ref_videos.ref_video_0"]) == "" {
			t.Fatal("bound reference video must remain connected")
		}
	})
}

func TestRepositoryVideoWorkflowsBindRatioQualityDurationAndFPS(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}
	tests := []struct {
		id  string
		fps float64
	}{
		{id: "h3-t2v", fps: 24},
		{id: "wan21-t2v", fps: 16},
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			workflow, err := registry.Get(test.id)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[FieldSource]WorkflowField{}
			for _, field := range workflow.Fields {
				fields[field.Source] = field
			}
			ratio, duration, fps, resolution := fields[FieldSourceAspectRatio], fields[FieldSourceDuration], fields[FieldSourceFPS], fields[FieldSourceResolution]
			if len(ratio.Options) != 8 || duration.Min == nil || *duration.Min != 5 || duration.Max == nil || *duration.Max != 15 ||
				fmt.Sprint(fps.Default) != fmt.Sprint(test.fps) || resolution.Node == "" || resolution.Input == "" || fmt.Sprint(resolution.Default) != "0.4" {
				t.Fatalf("screen fields = ratioOptions:%d ratio:%+v duration:%+v fpsDefault:%#v resolution:%+v", len(ratio.Options), ratio, duration, fps.Default, resolution)
			}
			graph, err := Bind(workflow, BindValues{
				Prompt:      "雨夜人物回头，镜头缓慢推进",
				AspectRatio: "2:3",
				Duration:    floatPointer(7),
				FPS:         floatPointer(test.fps),
				Resolution:  "480p",
			})
			if err != nil {
				t.Fatalf("Bind: %v", err)
			}
			if got := graphInputString(t, graph, ratio.Node, ratio.Input); got != "2:3 (Portrait Photo)" {
				t.Fatalf("aspect ratio = %q", got)
			}
			if got := graphInputNumber(t, graph, duration.Node, duration.Input); got != "7" {
				t.Fatalf("duration = %q", got)
			}
			if got := graphInputNumber(t, graph, fps.Node, fps.Input); got != fmt.Sprint(test.fps) {
				t.Fatalf("fps = %q", got)
			}
			if got := graphInputNumber(t, graph, resolution.Node, resolution.Input); got != "0.4" {
				t.Fatalf("resolution megapixels = %q", got)
			}
		})
	}
}

func TestRepositoryFrameInterpolationWorkflowUsesFloatFPSOutput(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}
	workflow, err := registry.Get("video-frame-interpolation-2x")
	if err != nil {
		t.Fatal(err)
	}
	inputs := mustGraphNode(t, workflow.Graph, "6")["inputs"].(map[string]any)
	link, ok := inputs["fps"].([]any)
	if !ok || len(link) != 2 || fmt.Sprint(link[0]) != "5" || fmt.Sprint(link[1]) != "0" {
		t.Fatalf("CreateVideo.fps must use ComfyMathExpression FLOAT output [5, 0], got %#v", inputs["fps"])
	}
}

func TestRepositoryLongVideoPostprocessWorkflowsBindOneSourceVideo(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}
	for _, workflowID := range []string{
		"mv-video-interpolate-2x-long",
		"mv-video-upscale-2x-long",
		"mv-video-enhance-2x-long",
	} {
		t.Run(workflowID, func(t *testing.T) {
			workflow, err := registry.Get(workflowID)
			if err != nil {
				t.Fatal(err)
			}
			graph, err := Bind(workflow, BindValues{
				Videos: []MediaValue{{Name: "mv-29s.mp4", Role: "reference_video", Order: 0}},
			})
			if err != nil {
				t.Fatalf("Bind: %v", err)
			}
			loadVideo := mustGraphNode(t, graph, "1")["inputs"].(map[string]any)
			if loadVideo["file"] != "mv-29s.mp4" {
				t.Fatalf("LoadVideo.file = %#v", loadVideo["file"])
			}
			processor := mustGraphNode(t, graph, "2")
			if processor["class_type"] != "MVLongVideoPostprocess" {
				t.Fatalf("processor = %#v", processor["class_type"])
			}
			saveVideo := mustGraphNode(t, graph, "3")["inputs"].(map[string]any)
			if got := graphLinkNode(saveVideo["video"]); got != "2" {
				t.Fatalf("SaveVideo.video = %q, want 2", got)
			}
		})
	}
}

func TestRepositoryAudioCinematicWorkflowPreservesAudioBeforeUpscale(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}
	workflow, err := registry.Get("h3-r2v-audio-cinematic-upscaled")
	if err != nil {
		t.Fatal(err)
	}
	images := make([]MediaValue, 0, 9)
	for index := 0; index < 9; index++ {
		images = append(images, MediaValue{
			Name:  fmt.Sprintf("reference-%d.png", index+1),
			Role:  "reference_image",
			Order: index,
		})
	}
	graph, err := Bind(workflow, BindValues{
		Prompt: "电影级近景演唱镜头，镜头缓慢推进",
		Images: images,
		Audios: []MediaValue{{Name: "voice.wav", Role: "reference_audio", Order: 0}},
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	h3 := mustGraphNode(t, graph, "136")["inputs"].(map[string]any)
	if got := graphLinkNode(h3["ref_audios.ref_audio_0"]); got != "152" {
		t.Fatalf("reference audio node = %q, want 152", got)
	}
	audioDecode := mustGraphNode(t, graph, "121")["inputs"].(map[string]any)
	if got := graphLinkNode(audioDecode["samples"]); got != "125" {
		t.Fatalf("audio decode input = %q, want pre-upscale node 125", got)
	}
	videoDecode := mustGraphNode(t, graph, "122")["inputs"].(map[string]any)
	if got := graphLinkNode(videoDecode["samples"]); got != "903" {
		t.Fatalf("video decode input = %q, want upscaled node 903", got)
	}
}

func TestRepositoryFirstFrameAudioCinematicTailChainBindsCurrentShot(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}
	workflow, err := registry.Get("h3-first-frame-audio-cinematic-tail-chain")
	if err != nil {
		t.Fatal(err)
	}
	graph, err := Bind(workflow, BindValues{
		Prompt: "同一人物在雨夜街头近景演唱，镜头缓慢推进",
		Images: []MediaValue{{Name: "shot-first-frame.png", Role: "first_frame", Order: 0}},
		Audios: []MediaValue{{Name: "shot-audio.wav", Role: "reference_audio", Order: 0}},
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	imageToVideo := mustGraphNode(t, graph, "136")["inputs"].(map[string]any)
	if got := graphLinkNode(imageToVideo["first_frame"]); got != "300" {
		t.Fatalf("first_frame node = %q, want 300", got)
	}
	if _, exists := imageToVideo["last_frame"]; exists {
		t.Fatal("tail-chain workflow must not bind a fixed last frame")
	}
	guide := mustGraphNode(t, graph, "150")["inputs"].(map[string]any)
	if got := graphLinkNode(guide["positive"]); got != "136" {
		t.Fatalf("guide positive node = %q, want 136", got)
	}
	if got := graphLinkNode(guide["audio"]); got != "152" {
		t.Fatalf("guide audio node = %q, want 152", got)
	}
	createVideo := mustGraphNode(t, graph, "130")["inputs"].(map[string]any)
	if got := graphLinkNode(createVideo["audio"]); got != "152" {
		t.Fatalf("final source audio node = %q, want 152", got)
	}
}

func TestRepositoryMVAudioSpineMultishotBindsSongAndReferences(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}
	workflow, err := registry.Get("h3-mv-audio-spine-multishot")
	if err != nil {
		t.Fatal(err)
	}
	graph, err := Bind(workflow, BindValues{
		Prompt: "镜头1人物演唱---镜头2侧面推进---镜头3转身---镜头4近景---镜头5拉远",
		Images: []MediaValue{
			{Name: "hero-close.png", Role: "reference_image", Order: 0},
			{Name: "hero-scene.png", Role: "reference_image", Order: 1},
		},
		Audios:   []MediaValue{{Name: "song-35s.wav", Role: "reference_audio", Order: 0}},
		Duration: floatPointer(35),
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	referenceOne := mustGraphNode(t, graph, "120")["inputs"].(map[string]any)
	if referenceOne["image"] != "hero-close.png" {
		t.Fatalf("reference 1 = %#v", referenceOne["image"])
	}
	referenceTwo := mustGraphNode(t, graph, "121")["inputs"].(map[string]any)
	if referenceTwo["image"] != "hero-scene.png" {
		t.Fatalf("reference 2 = %#v", referenceTwo["image"])
	}
	sampler := mustGraphNode(t, graph, "133")["inputs"].(map[string]any)
	if got := graphLinkNode(sampler["guide_audio"]); got != "131" {
		t.Fatalf("guide audio node = %q, want 131", got)
	}
	if got := graphLinkNode(sampler["reference_images"]); got != "120" {
		t.Fatalf("character reference node = %q, want 120", got)
	}
	if got := graphLinkNode(sampler["reference_video"]); got != "122" {
		t.Fatalf("scene reference node = %q, want 122", got)
	}
	createVideo := mustGraphNode(t, graph, "140")["inputs"].(map[string]any)
	if got := graphLinkNode(createVideo["audio"]); got != "131" {
		t.Fatalf("final source audio node = %q, want 131", got)
	}
	if got := graphLinkNode(createVideo["images"]); got != "134" {
		t.Fatalf("trimmed frame node = %q, want 134", got)
	}
}

func TestRepositoryCandidateH3WorkflowsBind720pAnd1080p(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}
	tests := []struct {
		id     string
		images []MediaValue
	}{
		{id: "h3-i2v-hq", images: []MediaValue{{Name: "first.png", Role: "first_frame", Order: 0}}},
		{id: "h3-r2v-cinematic", images: []MediaValue{{Name: "one.png", Role: "reference_image", Order: 0}, {Name: "two.png", Role: "reference_image", Order: 1}}},
		{id: "h3-r2v-cinematic-upscaled", images: []MediaValue{{Name: "one.png", Role: "reference_image", Order: 0}, {Name: "two.png", Role: "reference_image", Order: 1}}},
	}
	for _, test := range tests {
		for resolution, megapixels := range map[string]string{"720p": "0.9", "1080p": "2"} {
			t.Run(test.id+"/"+resolution, func(t *testing.T) {
				workflow, err := registry.Get(test.id)
				if err != nil {
					t.Fatal(err)
				}
				var screen WorkflowField
				for _, field := range workflow.Fields {
					if field.Source == FieldSourceResolution {
						screen = field
						break
					}
				}
				if screen.Node == "" {
					t.Fatal("resolution field missing")
				}
				graph, err := Bind(workflow, BindValues{
					Prompt:      "电影感人物镜头",
					Images:      test.images,
					AspectRatio: "16:9",
					Resolution:  resolution,
				})
				if err != nil {
					t.Fatalf("Bind: %v", err)
				}
				if got := graphInputNumber(t, graph, screen.Node, screen.Input); got != megapixels {
					t.Fatalf("resolution megapixels = %q, want %s", got, megapixels)
				}
			})
		}
	}
}

func floatPointer(value float64) *float64 {
	return &value
}

func graphLinkNode(value any) string {
	link, _ := value.([]any)
	if len(link) != 2 {
		return ""
	}
	node, _ := link[0].(string)
	return node
}
