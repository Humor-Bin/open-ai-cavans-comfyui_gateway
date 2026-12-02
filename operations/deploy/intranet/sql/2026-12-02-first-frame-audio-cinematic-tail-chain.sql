\set ON_ERROR_STOP on

BEGIN;

INSERT INTO channel_models (
  id,
  channel_id,
  model_key,
  provider_model_key,
  display_name,
  channel_label,
  tags,
  description,
  sort_order,
  icon,
  capability,
  protocol,
  protocol_release,
  billing_mode,
  unit_price_microcredits,
  price_configured,
  price_version,
  enabled,
  capability_config_json,
  capability_version,
  catalog_model_key,
  reference_video_billing,
  created_at,
  updated_at
)
VALUES (
  'MODEL_000098',
  'CHANNEL_000001',
  'h3-first-frame-audio-cinematic-tail-chain',
  'h3-first-frame-audio-cinematic-tail-chain',
  'MiniMax H3 首帧原声电影级尾帧链',
  '',
  '[]',
  '当前镜首帧 + 当前镜歌曲片段；H3 唱演、电影感 LoRA 与 latent 2x，最终保留源歌曲音轨。尾帧由画布提取后作为下一镜首帧。5–15 秒、24 fps',
  0,
  NULL,
  'video',
  'local-comfyui-video',
  :'plugin_sha256',
  'fixed_request',
  0,
  true,
  1,
  true,
  '{"version":1,"video":{"references":{"promptMaxChars":8000,"minImages":1,"maxImages":1,"maxImageBytes":31457280,"minVideos":0,"maxVideos":0,"maxAudioBytes":15728640,"maxAudioDurationSeconds":15,"minAudios":1,"maxAudios":1},"duration":{"selection":"range","min":5,"max":15,"step":1,"default":5},"ratios":["1:1","2:3","3:2","3:4","4:3","9:16","16:9","21:9"],"defaultRatio":"9:16","resolutions":["480p","720p","1080p"],"defaultResolution":"480p","generateAudio":{"supported":true,"default":true},"watermark":{"supported":false,"default":false},"operations":["image_to_video"],"defaultOperation":"image_to_video"}}',
  1,
  '',
  false,
  now(),
  now()
)
ON CONFLICT (id) DO UPDATE SET
  channel_id = EXCLUDED.channel_id,
  model_key = EXCLUDED.model_key,
  provider_model_key = EXCLUDED.provider_model_key,
  display_name = EXCLUDED.display_name,
  channel_label = EXCLUDED.channel_label,
  tags = EXCLUDED.tags,
  description = EXCLUDED.description,
  sort_order = EXCLUDED.sort_order,
  capability = EXCLUDED.capability,
  protocol = EXCLUDED.protocol,
  protocol_release = EXCLUDED.protocol_release,
  billing_mode = EXCLUDED.billing_mode,
  unit_price_microcredits = EXCLUDED.unit_price_microcredits,
  price_configured = EXCLUDED.price_configured,
  price_version = EXCLUDED.price_version,
  enabled = EXCLUDED.enabled,
  capability_config_json = EXCLUDED.capability_config_json,
  capability_version = channel_models.capability_version + 1,
  catalog_model_key = EXCLUDED.catalog_model_key,
  reference_video_billing = EXCLUDED.reference_video_billing,
  deleted_at = NULL,
  updated_at = now();

UPDATE model_channels
SET models_json = CASE
      WHEN models_json::jsonb @> '["h3-first-frame-audio-cinematic-tail-chain"]'::jsonb
        THEN models_json
      ELSE (models_json::jsonb || '["h3-first-frame-audio-cinematic-tail-chain"]'::jsonb)::text
    END,
    updated_at = now()
WHERE id = 'CHANNEL_000001';

COMMIT;
