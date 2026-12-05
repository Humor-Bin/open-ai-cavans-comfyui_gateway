\set ON_ERROR_STOP on

BEGIN;

UPDATE channel_models
SET display_name = CASE capability_config_json::jsonb #>> '{video,defaultOperation}'
      WHEN 'image_to_video' THEN '图生视频'
      WHEN 'reference_to_video' THEN '参考生视频'
      WHEN 'text_to_video' THEN '文生视频'
      WHEN 'video_to_video' THEN '视频处理'
      WHEN 'audio_to_video' THEN '音频生视频'
      ELSE display_name
    END,
    channel_label = CASE model_key
      WHEN 'h3-mv-audio-spine-multishot' THEN 'H3多镜MV · 29–40秒 · 2图+歌曲'
      WHEN 'mv-video-interpolate-2x-long' THEN '长视频补帧 · FILM 2x · 1–40秒'
      WHEN 'mv-video-upscale-2x-long' THEN '长视频超分 · OmniSR 2x · 1–40秒'
      WHEN 'mv-video-enhance-2x-long' THEN '长视频补帧+超分 · 48fps+2x · 1–40秒'
      ELSE channel_label
    END,
    updated_at = now()
WHERE channel_id = 'CHANNEL_000001'
  AND capability = 'video'
  AND deleted_at IS NULL;

COMMIT;
