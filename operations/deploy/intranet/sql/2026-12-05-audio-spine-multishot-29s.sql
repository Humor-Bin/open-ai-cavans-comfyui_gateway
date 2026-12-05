\set ON_ERROR_STOP on

BEGIN;

UPDATE channel_models
SET description = '两张角色/场景参考图 + 一段 29–40 秒歌曲，固定五镜，整曲音频脊柱驱动 H3 唱演，电影感 LoRA 与 latent 2x，最终重新封装原始歌曲。',
    capability_config_json = '{"version":1,"video":{"references":{"promptMaxChars":16000,"minImages":2,"maxImages":2,"maxImageBytes":31457280,"minVideos":0,"maxVideos":0,"maxVideoBytes":0,"maxVideoDurationSeconds":0,"minAudios":1,"maxAudios":1,"maxAudioBytes":67108864,"maxAudioDurationSeconds":40},"duration":{"selection":"range","min":29,"max":40,"step":1,"default":29},"ratios":["1:1","2:3","3:2","3:4","4:3","9:16","16:9","21:9"],"defaultRatio":"9:16","resolutions":["480p","720p","1080p"],"defaultResolution":"480p","generateAudio":{"supported":true,"default":true},"watermark":{"supported":false,"default":false},"operations":["reference_to_video"],"defaultOperation":"reference_to_video"}}',
    capability_version = capability_version + 1,
    updated_at = now()
WHERE id = 'MODEL_000099'
  AND model_key = 'h3-mv-audio-spine-multishot';

COMMIT;
