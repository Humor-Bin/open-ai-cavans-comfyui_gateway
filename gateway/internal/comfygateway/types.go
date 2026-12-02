package comfygateway

import (
	"bytes"
	"encoding/json"
)

type Capability string

const (
	CapabilityImage Capability = "image"
	CapabilityVideo Capability = "video"
	CapabilityAudio Capability = "audio"
)

const (
	CatalogStatusProduction = "production"
	CatalogStatusCandidate  = "candidate"
)

type FieldSource string

const (
	FieldSourcePrompt       FieldSource = "prompt"
	FieldSourceImage        FieldSource = "image"
	FieldSourceVideo        FieldSource = "video"
	FieldSourceAudio        FieldSource = "audio"
	FieldSourceMask         FieldSource = "mask"
	FieldSourceSeed         FieldSource = "seed"
	FieldSourceWidth        FieldSource = "width"
	FieldSourceHeight       FieldSource = "height"
	FieldSourceAspectRatio  FieldSource = "aspect_ratio"
	FieldSourceResolution   FieldSource = "resolution"
	FieldSourceDuration     FieldSource = "duration"
	FieldSourceFPS          FieldSource = "fps"
	FieldSourceCount        FieldSource = "count"
	FieldSourceInstructions FieldSource = "instructions"
	FieldSourceLyrics       FieldSource = "lyrics"
	FieldSourceTags         FieldSource = "tags"
	FieldSourceVoice        FieldSource = "voice_description"
	FieldSourceBPM          FieldSource = "bpm"
	FieldSourceKeyScale     FieldSource = "keyscale"
	FieldSourceLanguage     FieldSource = "language"
	FieldSourceSpeed        FieldSource = "speed"
	FieldSourceEmotion      FieldSource = "emotion"
	FieldSourceConstant     FieldSource = "constant"
)

type WorkflowField struct {
	ID            string      `json:"id"`
	Source        FieldSource `json:"source,omitempty"`
	Node          string      `json:"node,omitempty"`
	Input         string      `json:"input,omitempty"`
	Name          string      `json:"name,omitempty"`
	Type          string      `json:"type,omitempty"`
	Required      bool        `json:"required,omitempty"`
	Default       any         `json:"default,omitempty"`
	Options       []string    `json:"options,omitempty"`
	Role          string      `json:"role,omitempty"`
	Order         *int        `json:"order,omitempty"`
	Min           *float64    `json:"min,omitempty"`
	Max           *float64    `json:"max,omitempty"`
	Step          *float64    `json:"step,omitempty"`
	RandomEnabled bool        `json:"random_enabled,omitempty"`
	Synthetic     bool        `json:"synthetic,omitempty"`
}

type WorkflowConfig struct {
	ID            string          `json:"id,omitempty"`
	Title         string          `json:"title,omitempty"`
	Capability    Capability      `json:"capability,omitempty"`
	Protocol      string          `json:"protocol,omitempty"`
	CatalogStatus string          `json:"catalog_status,omitempty"`
	Operations    []string        `json:"operations,omitempty"`
	Pool          string          `json:"pool,omitempty"`
	Fields        []WorkflowField `json:"fields,omitempty"`
}

type Workflow struct {
	ID            string            `json:"id"`
	Path          string            `json:"path"`
	ConfigPath    string            `json:"configPath,omitempty"`
	Title         string            `json:"title"`
	Capability    Capability        `json:"capability"`
	Protocol      string            `json:"protocol"`
	CatalogStatus string            `json:"catalogStatus"`
	Operations    []string          `json:"operations,omitempty"`
	Pool          string            `json:"pool,omitempty"`
	Fields        []WorkflowField   `json:"fields,omitempty"`
	Graph         map[string]any    `json:"graph"`
	Digest        string            `json:"digest"`
	Size          int64             `json:"size"`
	Extra         map[string]string `json:"extra,omitempty"`
}

type WorkflowInfo struct {
	ID            string     `json:"id"`
	File          string     `json:"file"`
	Title         string     `json:"title"`
	Capability    Capability `json:"capability"`
	Protocol      string     `json:"protocol"`
	CatalogStatus string     `json:"catalogStatus"`
	Pool          string     `json:"pool,omitempty"`
	OutputKind    Capability `json:"outputKind"`
	Digest        string     `json:"digest"`
	Size          int64      `json:"size"`
	FieldCount    int        `json:"fieldCount"`
}

type MediaValue struct {
	Name  string `json:"name"`
	Role  string `json:"role,omitempty"`
	Order int    `json:"order,omitempty"`
}

type BindValues struct {
	Prompt           string
	Images           []MediaValue
	Videos           []MediaValue
	Audios           []MediaValue
	Mask             *MediaValue
	Width            *int
	Height           *int
	Count            *int
	Duration         *float64
	FPS              *float64
	Seed             *int64
	AspectRatio      string
	Resolution       string
	Instructions     string
	Lyrics           string
	Tags             string
	VoiceDescription string
	BPM              *int64
	KeyScale         string
	Language         string
	Speed            *float64
	Emotion          string
	Constants        map[string]any
}

type NativeMedia struct {
	ID       string `json:"id,omitempty"`
	URL      string `json:"url,omitempty"`
	DataURL  string `json:"dataUrl,omitempty"`
	Name     string `json:"name,omitempty"`
	Role     string `json:"role,omitempty"`
	MIMEType string `json:"mimeType,omitempty"`
	Order    int    `json:"order,omitempty"`
}

type NativeCreateRequest struct {
	WorkflowID       string        `json:"workflowId"`
	Capability       Capability    `json:"capability,omitempty"`
	Operation        string        `json:"operation,omitempty"`
	Prompt           string        `json:"prompt,omitempty"`
	Images           []NativeMedia `json:"images,omitempty"`
	Videos           []NativeMedia `json:"videos,omitempty"`
	Audios           []NativeMedia `json:"audios,omitempty"`
	Mask             *NativeMedia  `json:"mask,omitempty"`
	Width            *int          `json:"width,omitempty"`
	Height           *int          `json:"height,omitempty"`
	Count            *int          `json:"count,omitempty"`
	Duration         *float64      `json:"duration,omitempty"`
	FPS              *float64      `json:"fps,omitempty"`
	Seed             *int64        `json:"seed,omitempty"`
	AspectRatio      string        `json:"aspectRatio,omitempty"`
	Resolution       string        `json:"resolution,omitempty"`
	Instructions     string        `json:"instructions,omitempty"`
	Lyrics           string        `json:"lyrics,omitempty"`
	Tags             string        `json:"tags,omitempty"`
	VoiceDescription string        `json:"voiceDescription,omitempty"`
	BPM              *int64        `json:"bpm,omitempty"`
	KeyScale         string        `json:"keyScale,omitempty"`
	Language         string        `json:"language,omitempty"`
	Speed            *float64      `json:"speed,omitempty"`
	Emotion          string        `json:"emotion,omitempty"`
	ClientID         string        `json:"clientId,omitempty"`
}

func decodeObject(data []byte) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value map[string]any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}
