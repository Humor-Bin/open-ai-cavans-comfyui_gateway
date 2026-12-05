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
VALUES
(
  'MODEL_000100',
  'CHANNEL_000001',
  'mv-video-interpolate-2x-long',
  'mv-video-interpolate-2x-long',
  '视频处理｜长视频补帧 2x',
  '',
  '[]',
  '最长40秒源视频，按120帧分块执行 FILM 2x 补帧，重叠帧对齐后无损拼接，并重新封装原始音轨。',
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
  '{"version":1,"video":{"references":{"promptMaxChars":8000,"minImages":0,"maxImages":0,"maxImageBytes":0,"minVideos":1,"maxVideos":1,"maxVideoBytes":536870912,"maxVideoDurationSeconds":40,"minAudios":0,"maxAudios":0,"maxAudioBytes":0,"maxAudioDurationSeconds":0},"duration":{"selection":"range","min":1,"max":40,"step":1,"default":29},"ratios":["9:16","16:9"],"defaultRatio":"9:16","resolutions":["480p"],"defaultResolution":"480p","generateAudio":{"supported":false,"default":false},"watermark":{"supported":false,"default":false},"operations":["video_to_video"],"defaultOperation":"video_to_video"}}',
  1,
  '',
  false,
  now(),
  now()
),
(
  'MODEL_000101',
  'CHANNEL_000001',
  'mv-video-upscale-2x-long',
  'mv-video-upscale-2x-long',
  '视频处理｜长视频超分 2x',
  '',
  '[]',
  '最长40秒源视频，按120帧分块执行 OmniSR 纹理超分并输出2x尺寸，重新封装原始音轨。',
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
  '{"version":1,"video":{"references":{"promptMaxChars":8000,"minImages":0,"maxImages":0,"maxImageBytes":0,"minVideos":1,"maxVideos":1,"maxVideoBytes":536870912,"maxVideoDurationSeconds":40,"minAudios":0,"maxAudios":0,"maxAudioBytes":0,"maxAudioDurationSeconds":0},"duration":{"selection":"range","min":1,"max":40,"step":1,"default":29},"ratios":["9:16","16:9"],"defaultRatio":"9:16","resolutions":["480p"],"defaultResolution":"480p","generateAudio":{"supported":false,"default":false},"watermark":{"supported":false,"default":false},"operations":["video_to_video"],"defaultOperation":"video_to_video"}}',
  1,
  '',
  false,
  now(),
  now()
),
(
  'MODEL_000102',
  'CHANNEL_000001',
  'mv-video-enhance-2x-long',
  'mv-video-enhance-2x-long',
  '视频处理｜长视频补帧+超分 2x',
  '',
  '[]',
  '最长40秒源视频，按120帧分块先执行 FILM 补帧、再执行 OmniSR 纹理超分，输出2x分辨率与2x帧率并重新封装原始音轨。',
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
  '{"version":1,"video":{"references":{"promptMaxChars":8000,"minImages":0,"maxImages":0,"maxImageBytes":0,"minVideos":1,"maxVideos":1,"maxVideoBytes":536870912,"maxVideoDurationSeconds":40,"minAudios":0,"maxAudios":0,"maxAudioBytes":0,"maxAudioDurationSeconds":0},"duration":{"selection":"range","min":1,"max":40,"step":1,"default":29},"ratios":["9:16","16:9"],"defaultRatio":"9:16","resolutions":["480p"],"defaultResolution":"480p","generateAudio":{"supported":false,"default":false},"watermark":{"supported":false,"default":false},"operations":["video_to_video"],"defaultOperation":"video_to_video"}}',
  1,
  '',
  false,
  now(),
  now()
)
ON CONFLICT (id) DO UPDATE SET
  display_name = EXCLUDED.display_name,
  description = EXCLUDED.description,
  capability = EXCLUDED.capability,
  protocol = EXCLUDED.protocol,
  protocol_release = EXCLUDED.protocol_release,
  capability_config_json = EXCLUDED.capability_config_json,
  capability_version = channel_models.capability_version + 1,
  enabled = true,
  deleted_at = NULL,
  updated_at = now();

UPDATE model_channels
SET models_json = (
      SELECT jsonb_agg(key ORDER BY first_position)
      FROM (
        SELECT key, min(position) AS first_position
        FROM (
          SELECT value AS key, ordinality AS position
          FROM jsonb_array_elements_text(models_json::jsonb) WITH ORDINALITY
          UNION ALL
          SELECT value AS key, 100000 + ordinality AS position
          FROM jsonb_array_elements_text(
            '["mv-video-interpolate-2x-long","mv-video-upscale-2x-long","mv-video-enhance-2x-long"]'::jsonb
          ) WITH ORDINALITY
        ) all_models
        GROUP BY key
      ) unique_models
    )::text,
    updated_at = now()
WHERE id = 'CHANNEL_000001';

COMMIT;
