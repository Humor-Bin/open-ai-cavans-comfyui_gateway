# Compshare MiniMax H3 接口字段

## 协议身份

- 插件 ID：`compshare-minimax-h3`
- Provider：
  - `compshare-h3-video`：视频
  - `compshare-h3-image`：图片
  - `compshare-indextts`：语音
- 默认 Base URL：`https://cp.compshare.cn`
- 鉴权：Bearer，密钥字段为 `apiKey`
- 密钥要求：使用 MiniMax H3 视频工作台生成的 `sk-ml-` 模型 API Key

## 视频

### 生命周期

| 功能 | 方法 | 路径 |
| --- | --- | --- |
| 创建 | POST | `/minimax/v2/video_generation` |
| 查询 | GET | `/minimax/v2/query/video_generation/{{taskId}}` |
| 取消 | DELETE | `/minimax/v2/video_generation/{{taskId}}` |

创建请求可带 `Idempotency-Key`。插件映射宿主生成的请求幂等键，并允许宿主对暂时性失败按原键重试。

### 统一字段

| 字段 | 上游映射 | 说明 |
| --- | --- | --- |
| `model` | `model` | `MiniMax-H3` 或别名 `minimax-h3-lite` |
| `prompt` | `content[type=text].text` | 纯文生视频必须非空；纯素材模式可省略 |
| `images` | `content[type=image_url]` | 保留 `first_frame`、`last_frame`、`reference_image` |
| `videos` | `content[type=video_url]` | 默认 `reference_video` |
| `audios` | `content[type=audio_url]` | 默认 `reference_audio` |
| `duration` | `duration` | 4-30 秒整数 |
| `resolution` | `resolution` | `480P`、`768P`、`1080P`、`2K`、`4K` |
| `aspectRatio` | `ratio` | 见下方比例表 |
| `generateAudio` | `mute_audio` | `false` 映射为 `mute_audio=true` |
| `watermark` | `aigc_watermark` | AIGC 水印 |
| `providerOptions.compshare-h3-video.use_context_ir` | `use_context_ir` | 默认 false，开启后产生上游额外费用 |
| `providerOptions.compshare-h3-video.skill_id` | `skill_id` | 必须与 `use_context_ir=true` 一起使用 |

比例支持：`adaptive`、`21:9`、`16:9`、`4:3`、`1:1`、`3:4`、`9:16`。

### 输入限制

- 图片最多 9 张；视频、音频各最多 3 个。
- 图片、视频、音频合计最多 12 个。
- 首帧、尾帧各最多 1 张；尾帧可以单独使用。
- 首尾帧不能与普通参考图片、参考视频或参考音频混用。
- 图片单张 30 MiB；视频单个 50 MiB；音频单个 15 MiB。
- 参考视频、参考音频每段及同类合计均应在 2-15.08 秒内。
- 图片宽高 256-5760 像素，宽高比 0.4-2.5。
- Data URL 请求体总大小不超过 72 MiB。
- 媒体可使用公网 HTTP(S) URL 或 Data URL；需要 Cookie、登录或额外请求头的地址不可用。

### 素材标签

- 参考图片：`<Picture 1>`、`<Picture 2>`。
- 参考视频：`<Video 1>`、`<Video 2>`。
- 参考音频：`<Audio 1>`、`<Audio 2>`。

标签按同类素材的 `order` 编号。插件只负责有序发送素材，不自动改写提示词中的编号。

### 状态和结果

- `scheduled`、`moderating`、`queued`：pending
- `running`：processing
- `succeeded`：succeeded
- `failed`、`blocked`：failed
- `cancelled`：cancelled

成功结果从 `task.content.url` 提取，并保留 `task.usage`。超分失败时上游可能交付 768P 原片，`task.resolution` 表示实际交付档位。

## 图片

### 生命周期

| 功能 | 方法 | 路径 |
| --- | --- | --- |
| 查询配置 | GET | `/image/v1/config?model=MiniMax-H3-Image` |
| 创建 | POST | `/image/v1/tasks` |
| 查询 | GET | `/image/v1/tasks/{{taskId}}` |
| 取消 | POST | `/image/v1/tasks/{{taskId}}/cancel` |
| 删除 | DELETE | `/image/v1/tasks/{{taskId}}` |
| 获取参考图上传地址 | POST | `/image/v1/upload_urls` |
| 登记参考图素材 | POST | `/image/v1/assets` |

生成插件执行创建、查询和取消。配置、上传、登记和删除属于管理或素材前置接口，不在当前生成适配器内。

### 创建字段

| 字段 | 上游映射 | 说明 |
| --- | --- | --- |
| `model` | `model` | 固定 `MiniMax-H3-Image` |
| `prompt` | `prompt` | 1-7000 Unicode 字符 |
| `aspectRatio` | `aspect_ratio` | 官方 10 种比例 |
| `resolution` | `resolution` | `1K`、`2K`、`4K`，默认 1K |
| `providerOptions.compshare-h3-image.optimize_prompt` | `optimize_prompt` | 默认 false |

比例：`21:9`、`16:9`、`5:4`、`4:3`、`3:2`、`1:1`、`2:3`、`3:4`、`4:5`、`9:16`。

创建必须带 `Idempotency-Key`。每次上游任务只生成一张 PNG；多张由宿主拆成多个任务。

### 当前不执行

图片参考图必须使用 `reference_images[].asset_id`，需要三段式素材上传。本插件版本明确拒绝 `request.images`，错误信息会指向 `assetUpload` 宿主能力缺口。

### 状态和结果

- `queued`、`moderating`、`prompt_queued`、`prompt_optimizing`：pending
- `running`、`generating`：processing
- `succeeded`：succeeded
- `failed`、`blocked`：failed
- `cancelled`：cancelled

成功结果从 `task.output_url` 提取，并保留 `point_cost`、`point_status`、`output_size` 等用量字段。

## 语音

### 生命周期

| 功能 | 方法 | 路径 |
| --- | --- | --- |
| 创建 | POST | `/audio/v1/speech/jobs` |
| 查询 | GET | `/audio/v1/speech/jobs/{{taskId}}` |
| 取消 | POST | `/audio/v1/speech/jobs/{{taskId}}/cancel` |
| 删除 | DELETE | `/audio/v1/speech/jobs/{{taskId}}` |
| 查询音色 | GET | `/audio/v1/voices` |
| 参考音频上传地址 | POST | `/audio/v1/upload_urls` |
| 登记参考音频 | POST | `/audio/v1/assets` |
| 创建自定义音色 | POST | `/audio/v1/voices` |
| 删除自定义音色 | DELETE | `/audio/v1/voices/{voice_id}` |
| 查询计价与余额 | GET | `/audio/v1/pricing` |

### 创建字段

| 字段 | 上游映射 | 说明 |
| --- | --- | --- |
| `model` | `model` | `indextts2.5` 或 `indextts2` |
| `prompt` | `text` | 最多 2000 Unicode 字符 |
| `providerOptions.compshare-indextts.voice_source` | `voice.source` | `preset` 或 `custom`，默认 `preset` |
| `extra.audioVoice` 或 `providerOptions.compshare-indextts.voice_id` | `voice.voice_id` | 必须是有效的 Compshare voice ID |
| `extra.audioLanguage` | `language` | 默认 `ZH` |
| `extra.audioSpeed` | `speed` | 0.5-2.0；0 或空值按 1 处理 |
| `extra.audioInstructions` | `emotion_description` | 非空时关闭自动情绪 |
| `providerOptions.compshare-indextts.auto_emotion` | `auto_emotion` | 默认 true |
| `providerOptions.compshare-indextts.emotion_strength` | `emotion_strength` | 0-1 |
| `providerOptions.compshare-indextts.emotion_audio_asset_id` | `emotion_audio_asset_id` | 需要素材上传能力 |
| `providerOptions.compshare-indextts.emotion_vector` | `emotion_vector` | 8 维数组 |
| `providerOptions.compshare-indextts.emotion_vector_mode` | `emotion_vector_mode` | `single` 或 `mixed` |
| `providerOptions.compshare-indextts.pronunciations` | `pronunciations` | 最多 100 条 |

语言：

- `indextts2.5`：`ZH`、`EN`、`JA`、`ES`、`AR`
- `indextts2`：`ZH`、`EN`

创建必须带 `Idempotency-Key`。结果固定为 WAV。

### 当前不执行

参考音频、情绪参考录音、自定义音色创建和 `voice.source=asset` 都需要先获取上传地址、PUT 文件并登记素材。本插件版本明确拒绝 `request.audios` 和 `voice_source=asset`。

调用者仍可直接填写当前组织已有的 preset 或 custom `voice_id`。音色目录接口不包含在声明式生成适配器内。

### 状态和结果

- `queued`：pending
- `generating`：processing
- `succeeded`：succeeded
- `failed`：failed
- `cancelled`：cancelled

成功结果从 `task.output_url` 提取，并保留正文计费字符数、任务积分、任务模型和输出大小。

## 错误

- 鉴权失败通常返回 HTTP 401。
- 参数错误通常返回 HTTP 400。
- 下游连接或响应解析失败可能返回 HTTP 502。
- 下游业务错误可能以 HTTP 200 返回非零 `RetCode`；插件按失败处理。
- 内容审核拦截映射为 Host failed，并尽量透传 `task.error.message` 或 `error_message`。

## 计费

Compshare 使用组织积分余额；Open AI Canvas 使用宿主自己的模型价格与账务。插件只保留上游 `point_cost`、`point_status`、usage 供核对，不改写宿主价格。

## 官方接口

- [视频任务 API](https://www.compshare.cn/docs/minimax-h3/api/minimax-h3-video-api)
- [MiniMax-H3-Image API](https://www.compshare.cn/docs/minimax-h3/api/minimax-h3-image-api)
- [IndexTTS 2.5 API](https://www.compshare.cn/docs/minimax-h3/api/text-to-speech-api)
- [IndexTTS2 API](https://www.compshare.cn/docs/minimax-h3/api/indextts2-api)

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "compshare-minimax-h3",
  "name": "Compshare MiniMax H3",
  "version": "0.1.0",
  "author": "影策",
  "description": "优云智算 Compshare MiniMax H3 视频、MiniMax-H3-Image 图片和 IndexTTS 语音独立协议插件。",
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>",
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "MiniMax H3 模块 API Key",
        "required": true,
        "description": "使用视频工作台生成的 sk-ml- API Key。"
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "compshare-h3-video",
        "label": "Compshare MiniMax H3 Video",
        "capabilities": [
          "video"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://cp.compshare.cn",
        "requiresPublicMediaUrls": false,
        "idempotentCreate": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "MiniMax-H3 或兼容别名 minimax-h3-lite。"
          },
          {
            "name": "prompt",
            "type": "string",
            "mapping": "content[type=text].text",
            "description": "纯文生视频必填；纯素材模式可省略。"
          },
          {
            "name": "images",
            "type": "media[]",
            "mapping": "content[type=image_url]",
            "description": "首帧、尾帧或参考图，按显式 role 和 order 发送。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "mapping": "content[type=video_url]",
            "description": "参考视频，默认 role=reference_video。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "mapping": "content[type=audio_url]",
            "description": "参考音频，默认 role=reference_audio。"
          },
          {
            "name": "duration",
            "type": "integer",
            "values": [
              "4",
              "5",
              "6",
              "7",
              "8",
              "9",
              "10",
              "11",
              "12",
              "13",
              "14",
              "15",
              "16",
              "17",
              "18",
              "19",
              "20",
              "21",
              "22",
              "23",
              "24",
              "25",
              "26",
              "27",
              "28",
              "29",
              "30"
            ],
            "mapping": "duration",
            "description": "4-30 秒整数，默认 5。"
          },
          {
            "name": "resolution",
            "type": "string",
            "values": [
              "480P",
              "768P",
              "1080P",
              "2K",
              "4K"
            ],
            "mapping": "resolution",
            "description": "区分大小写，默认 768P。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "values": [
              "adaptive",
              "21:9",
              "16:9",
              "4:3",
              "1:1",
              "3:4",
              "9:16"
            ],
            "mapping": "ratio",
            "description": "默认 16:9。"
          },
          {
            "name": "generateAudio",
            "type": "boolean",
            "mapping": "mute_audio",
            "description": "false 映射为 mute_audio=true。"
          },
          {
            "name": "watermark",
            "type": "boolean",
            "mapping": "aigc_watermark",
            "description": "AIGC 水印。"
          },
          {
            "name": "use_context_ir",
            "type": "boolean",
            "mapping": "use_context_ir",
            "description": "providerOptions.compshare-h3-video.use_context_ir，默认 false。"
          },
          {
            "name": "skill_id",
            "type": "string",
            "mapping": "skill_id",
            "description": "providerOptions.compshare-h3-video.skill_id。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$in": [
                {
                  "$ref": "request.model"
                },
                [
                  "MiniMax-H3",
                  "minimax-h3-lite"
                ]
              ]
            },
            "message": "Compshare H3 视频仅支持 MiniMax-H3 或 minimax-h3-lite"
          },
          {
            "assert": {
              "$or": [
                {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$gt": [
                    {
                      "$add": [
                        {
                          "$len": {
                            "$ref": "request.images"
                          }
                        },
                        {
                          "$len": {
                            "$ref": "request.videos"
                          }
                        },
                        {
                          "$len": {
                            "$ref": "request.audios"
                          }
                        }
                      ]
                    },
                    0
                  ]
                }
              ]
            },
            "message": "Compshare H3 纯文生视频必须提供非空提示词"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                9
              ]
            },
            "message": "Compshare H3 最多支持 9 张图片"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.videos"
                  }
                },
                3
              ]
            },
            "message": "Compshare H3 最多支持 3 个参考视频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.audios"
                  }
                },
                3
              ]
            },
            "message": "Compshare H3 最多支持 3 个参考音频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$add": [
                    {
                      "$len": {
                        "$ref": "request.images"
                      }
                    },
                    {
                      "$len": {
                        "$ref": "request.videos"
                      }
                    },
                    {
                      "$len": {
                        "$ref": "request.audios"
                      }
                    }
                  ]
                },
                12
              ]
            },
            "message": "Compshare H3 图片、视频和音频合计最多 12 个"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.images"
                      },
                      "as": "media",
                      "where": {
                        "$eq": [
                          {
                            "$ref": "media.role"
                          },
                          "first_frame"
                        ]
                      }
                    }
                  }
                },
                1
              ]
            },
            "message": "Compshare H3 最多只能有一个首帧"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.images"
                      },
                      "as": "media",
                      "where": {
                        "$eq": [
                          {
                            "$ref": "media.role"
                          },
                          "last_frame"
                        ]
                      }
                    }
                  }
                },
                1
              ]
            },
            "message": "Compshare H3 最多只能有一个尾帧"
          },
          {
            "assert": {
              "$not": {
                "$and": [
                  {
                    "$gt": [
                      {
                        "$len": {
                          "$filter": {
                            "from": {
                              "$ref": "request.images"
                            },
                            "as": "media",
                            "where": {
                              "$in": [
                                {
                                  "$ref": "media.role"
                                },
                                [
                                  "first_frame",
                                  "last_frame"
                                ]
                              ]
                            }
                          }
                        }
                      },
                      0
                    ]
                  },
                  {
                    "$or": [
                      {
                        "$gt": [
                          {
                            "$len": {
                              "$filter": {
                                "from": {
                                  "$ref": "request.images"
                                },
                                "as": "media",
                                "where": {
                                  "$eq": [
                                    {
                                      "$ref": "media.role"
                                    },
                                    "reference_image"
                                  ]
                                }
                              }
                            }
                          },
                          0
                        ]
                      },
                      {
                        "$gt": [
                          {
                            "$len": {
                              "$ref": "request.videos"
                            }
                          },
                          0
                        ]
                      },
                      {
                        "$gt": [
                          {
                            "$len": {
                              "$ref": "request.audios"
                            }
                          },
                          0
                        ]
                      }
                    ]
                  }
                ]
              }
            },
            "message": "Compshare H3 首尾帧不能与参考图片、参考视频或参考音频混用"
          },
          {
            "assert": {
              "$and": [
                {
                  "$gte": [
                    {
                      "$ref": "request.duration"
                    },
                    4
                  ]
                },
                {
                  "$lte": [
                    {
                      "$ref": "request.duration"
                    },
                    30
                  ]
                }
              ]
            },
            "message": "Compshare H3 duration 必须在 4-30 秒之间"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "request.resolution"
                },
                [
                  "",
                  "480P",
                  "768P",
                  "1080P",
                  "2K",
                  "4K"
                ]
              ]
            },
            "message": "Compshare H3 resolution 仅支持 480P、768P、1080P、2K、4K"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "request.aspectRatio"
                },
                [
                  "",
                  "adaptive",
                  "21:9",
                  "16:9",
                  "4:3",
                  "1:1",
                  "3:4",
                  "9:16"
                ]
              ]
            },
            "message": "Compshare H3 ratio 不受支持"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.images"
                      },
                      "as": "media",
                      "where": {
                        "$gt": [
                          {
                            "$ref": "media.metadata.bytes"
                          },
                          31457280
                        ]
                      }
                    }
                  }
                },
                0
              ]
            },
            "message": "Compshare H3 单张图片不能超过 30 MiB"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.videos"
                      },
                      "as": "media",
                      "where": {
                        "$gt": [
                          {
                            "$ref": "media.metadata.bytes"
                          },
                          52428800
                        ]
                      }
                    }
                  }
                },
                0
              ]
            },
            "message": "Compshare H3 单个参考视频不能超过 50 MiB"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$filter": {
                      "from": {
                        "$ref": "request.audios"
                      },
                      "as": "media",
                      "where": {
                        "$gt": [
                          {
                            "$ref": "media.metadata.bytes"
                          },
                          15728640
                        ]
                      }
                    }
                  }
                },
                0
              ]
            },
            "message": "Compshare H3 单个参考音频不能超过 15 MiB"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/minimax/v2/video_generation",
          "contentType": "application/json",
          "headers": {
            "Idempotency-Key": {
              "$ref": "request.extra.idempotencyKey"
            }
          },
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "content": {
              "$concatArrays": [
                {
                  "$if": {
                    "condition": {
                      "$gt": [
                        {
                          "$len": {
                            "$trim": {
                              "$ref": "request.prompt"
                            }
                          }
                        },
                        0
                      ]
                    },
                    "then": [
                      {
                        "type": "text",
                        "text": {
                          "$ref": "request.prompt"
                        }
                      }
                    ],
                    "else": []
                  }
                },
                {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$ref": "request.images"
                      }
                    },
                    "as": "media",
                    "in": {
                      "type": "image_url",
                      "image_url": {
                        "url": {
                          "$ref": "media.value"
                        }
                      },
                      "role": {
                        "$coalesce": [
                          {
                            "$ref": "media.role"
                          },
                          "first_frame"
                        ]
                      }
                    }
                  }
                },
                {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$ref": "request.videos"
                      }
                    },
                    "as": "media",
                    "in": {
                      "type": "video_url",
                      "video_url": {
                        "url": {
                          "$ref": "media.value"
                        }
                      },
                      "role": {
                        "$coalesce": [
                          {
                            "$ref": "media.role"
                          },
                          "reference_video"
                        ]
                      }
                    }
                  }
                },
                {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$ref": "request.audios"
                      }
                    },
                    "as": "media",
                    "in": {
                      "type": "audio_url",
                      "audio_url": {
                        "url": {
                          "$ref": "media.value"
                        }
                      },
                      "role": {
                        "$coalesce": [
                          {
                            "$ref": "media.role"
                          },
                          "reference_audio"
                        ]
                      }
                    }
                  }
                }
              ]
            },
            "duration": {
              "$ref": "request.duration"
            },
            "resolution": {
              "$coalesce": [
                {
                  "$ref": "request.resolution"
                },
                "768P"
              ]
            },
            "ratio": {
              "$coalesce": [
                {
                  "$ref": "request.aspectRatio"
                },
                "16:9"
              ]
            },
            "aigc_watermark": {
              "$ref": "request.watermark"
            },
            "mute_audio": {
              "$if": {
                "condition": {
                  "$ref": "request.generateAudio"
                },
                "then": false,
                "else": true
              }
            },
            "use_context_ir": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.compshare-h3-video.use_context_ir"
                },
                false
              ]
            },
            "skill_id": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.compshare-h3-video.skill_id"
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/minimax/v2/query/video_generation/{{taskId}}"
        },
        "cancel": {
          "method": "DELETE",
          "path": "/minimax/v2/video_generation/{{taskId}}"
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.task.id"
              },
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "taskId"
              }
            ]
          },
          "status": {
            "$switch": {
              "cases": [
                {
                  "when": {
                    "$in": [
                      {
                        "$ref": "response.task.status"
                      },
                      [
                        "scheduled",
                        "moderating",
                        "queued"
                      ]
                    ]
                  },
                  "then": "pending"
                },
                {
                  "when": {
                    "$in": [
                      {
                        "$ref": "response.task.status"
                      },
                      [
                        "running"
                      ]
                    ]
                  },
                  "then": "processing"
                },
                {
                  "when": {
                    "$eq": [
                      {
                        "$ref": "response.task.status"
                      },
                      "succeeded"
                    ]
                  },
                  "then": "succeeded"
                },
                {
                  "when": {
                    "$eq": [
                      {
                        "$ref": "response.task.status"
                      },
                      "cancelled"
                    ]
                  },
                  "then": "cancelled"
                },
                {
                  "when": {
                    "$in": [
                      {
                        "$ref": "response.task.status"
                      },
                      [
                        "failed",
                        "blocked"
                      ]
                    ]
                  },
                  "then": "failed"
                }
              ],
              "default": {
                "$ref": "response.task.status"
              }
            }
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.task.error.message"
              },
              {
                "$ref": "response.task.error"
              },
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.Message"
              },
              {
                "$ref": "response.message"
              }
            ]
          },
          "videos": {
            "$coalesce": [
              {
                "$ref": "response.task.content.url"
              },
              {
                "$ref": "response.content.url"
              },
              {
                "$ref": "response.video_url"
              }
            ]
          },
          "usage": {
            "$ref": "response.task.usage"
          },
          "resultEphemeral": true,
          "errorPaths": [
            "task.error.code",
            "RetCode",
            "error.code"
          ]
        }
      },
      {
        "id": "compshare-h3-image",
        "label": "Compshare MiniMax-H3-Image",
        "capabilities": [
          "image"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://cp.compshare.cn",
        "requiresPublicMediaUrls": false,
        "idempotentCreate": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "imageParameters": [
          {
            "name": "size",
            "label": "画幅比例",
            "type": "string",
            "binding": "aspectRatio",
            "encoding": "ratio",
            "values": [
              "21:9",
              "16:9",
              "5:4",
              "4:3",
              "3:2",
              "1:1",
              "2:3",
              "3:4",
              "4:5",
              "9:16"
            ],
            "default": "1:1",
            "pricing": true
          },
          {
            "name": "imageResolution",
            "label": "分辨率",
            "type": "string",
            "binding": "resolution",
            "values": [
              "1K",
              "2K",
              "4K"
            ],
            "default": "1K",
            "pricing": true
          },
          {
            "name": "count",
            "label": "单任务生成数量",
            "type": "integer",
            "binding": "imageCount",
            "min": 1,
            "max": 1,
            "step": 1,
            "default": 1,
            "enabled": false
          },
          {
            "name": "optimizePrompt",
            "label": "提示词优化",
            "type": "boolean",
            "binding": "providerOptions.compshare-h3-image.optimize_prompt",
            "default": false
          }
        ],
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "固定为 MiniMax-H3-Image。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "prompt",
            "description": "图片提示词，1-7000 Unicode 字符。"
          },
          {
            "name": "images",
            "type": "media[]",
            "mapping": "reference_images[].asset_id",
            "description": "需要宿主 assetUpload 支持，当前版本明确拒绝。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "mapping": "aspect_ratio",
            "description": "官方 10 种比例，默认 1:1。"
          },
          {
            "name": "resolution",
            "type": "string",
            "mapping": "resolution",
            "description": "1K、2K、4K，默认 1K。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "mapping": "optimize_prompt",
            "description": "支持 providerOptions.compshare-h3-image.optimize_prompt。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$eq": [
                {
                  "$ref": "request.model"
                },
                "MiniMax-H3-Image"
              ]
            },
            "message": "Compshare 图片模型必须为 MiniMax-H3-Image"
          },
          {
            "assert": {
              "$and": [
                {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      }
                    },
                    7000
                  ]
                }
              ]
            },
            "message": "Compshare 图片提示词必须为 1-7000 个字符"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "request.aspectRatio"
                },
                [
                  "",
                  "21:9",
                  "16:9",
                  "5:4",
                  "4:3",
                  "3:2",
                  "1:1",
                  "2:3",
                  "3:4",
                  "4:5",
                  "9:16"
                ]
              ]
            },
            "message": "Compshare H3 Image aspect_ratio 不受支持"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "request.resolution"
                },
                [
                  "",
                  "1K",
                  "2K",
                  "4K"
                ]
              ]
            },
            "message": "Compshare H3 Image 分辨率仅支持 1K、2K、4K"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                0
              ]
            },
            "message": "当前宿主尚不支持 Compshare assetUpload 三段式素材上传，请移除参考图或升级宿主后再使用"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/image/v1/tasks",
          "contentType": "application/json",
          "headers": {
            "Idempotency-Key": {
              "$ref": "request.extra.idempotencyKey"
            }
          },
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "prompt": {
              "$ref": "request.prompt"
            },
            "optimize_prompt": {
              "$coalesce": [
                {
                  "$ref": "request.providerOptions.compshare-h3-image.optimize_prompt"
                },
                false
              ]
            },
            "aspect_ratio": {
              "$coalesce": [
                {
                  "$ref": "request.aspectRatio"
                },
                "1:1"
              ]
            },
            "resolution": {
              "$coalesce": [
                {
                  "$ref": "request.resolution"
                },
                "1K"
              ]
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/image/v1/tasks/{{taskId}}"
        },
        "cancel": {
          "method": "POST",
          "path": "/image/v1/tasks/{{taskId}}/cancel"
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.task.task_id"
              },
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "taskId"
              }
            ]
          },
          "status": {
            "$switch": {
              "cases": [
                {
                  "when": {
                    "$in": [
                      {
                        "$ref": "response.task.status"
                      },
                      [
                        "queued",
                        "moderating",
                        "prompt_queued",
                        "prompt_optimizing"
                      ]
                    ]
                  },
                  "then": "pending"
                },
                {
                  "when": {
                    "$in": [
                      {
                        "$ref": "response.task.status"
                      },
                      [
                        "running",
                        "generating"
                      ]
                    ]
                  },
                  "then": "processing"
                },
                {
                  "when": {
                    "$eq": [
                      {
                        "$ref": "response.task.status"
                      },
                      "succeeded"
                    ]
                  },
                  "then": "succeeded"
                },
                {
                  "when": {
                    "$eq": [
                      {
                        "$ref": "response.task.status"
                      },
                      "cancelled"
                    ]
                  },
                  "then": "cancelled"
                },
                {
                  "when": {
                    "$in": [
                      {
                        "$ref": "response.task.status"
                      },
                      [
                        "failed",
                        "blocked"
                      ]
                    ]
                  },
                  "then": "failed"
                }
              ],
              "default": {
                "$ref": "response.task.status"
              }
            }
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.task.error_message"
              },
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.Message"
              },
              {
                "$ref": "response.message"
              }
            ]
          },
          "images": {
            "$coalesce": [
              {
                "$ref": "response.task.output_url"
              },
              {
                "$ref": "response.output_url"
              }
            ]
          },
          "usage": {
            "point_cost": {
              "$ref": "response.task.point_cost"
            },
            "point_status": {
              "$ref": "response.task.point_status"
            },
            "output_size": {
              "$ref": "response.task.output_size"
            },
            "effective_prompt": {
              "$ref": "response.task.effective_prompt"
            }
          },
          "resultEphemeral": true,
          "errorPaths": [
            "RetCode",
            "error.code",
            "error.type"
          ]
        }
      },
      {
        "id": "compshare-indextts",
        "label": "Compshare IndexTTS",
        "capabilities": [
          "audio"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://cp.compshare.cn",
        "requiresPublicMediaUrls": false,
        "idempotentCreate": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "description": "indextts2.5 或 indextts2。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": true,
            "mapping": "text",
            "description": "正文，最多 2000 Unicode 字符。"
          },
          {
            "name": "voice_source",
            "type": "string",
            "mapping": "voice.source",
            "description": "preset 或 custom，默认 preset。"
          },
          {
            "name": "voice_id",
            "type": "string",
            "mapping": "voice.voice_id",
            "description": "有效音色 ID；来源 extra.audioVoice 或 providerOptions。"
          },
          {
            "name": "language",
            "type": "string",
            "mapping": "language",
            "description": "ZH、EN、JA、ES、AR；不同模型支持范围不同。"
          },
          {
            "name": "speed",
            "type": "number",
            "mapping": "speed",
            "description": "0.5-2.0；0 或空值按 1.0。"
          },
          {
            "name": "emotion_description",
            "type": "string",
            "mapping": "emotion_description",
            "description": "最多 200 字符，来源 extra.audioInstructions。"
          },
          {
            "name": "providerOptions",
            "type": "object",
            "mapping": "IndexTTS extensions",
            "description": "支持 voice_source、voice_id、情绪、读音等扩展字段。"
          }
        ],
        "validations": [
          {
            "assert": {
              "$in": [
                {
                  "$ref": "request.model"
                },
                [
                  "indextts2.5",
                  "indextts2"
                ]
              ]
            },
            "message": "Compshare IndexTTS 仅支持 indextts2.5 或 indextts2"
          },
          {
            "assert": {
              "$and": [
                {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$lte": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      }
                    },
                    2000
                  ]
                }
              ]
            },
            "message": "Compshare IndexTTS 正文必须为 1-2000 个字符"
          },
          {
            "assert": {
              "$eq": [
                {
                  "$len": {
                    "$ref": "request.audios"
                  }
                },
                0
              ]
            },
            "message": "当前宿主尚不支持 Compshare assetUpload 三段式素材上传，请移除参考音频或升级宿主后再使用"
          },
          {
            "assert": {
              "$in": [
                {
                  "$coalesce": [
                    {
                      "$ref": "request.providerOptions.compshare-indextts.voice_source"
                    },
                    "preset"
                  ]
                },
                [
                  "preset",
                  "custom"
                ]
              ]
            },
            "message": "Compshare IndexTTS 当前仅支持 preset 或 custom voice_id；asset 音色需要 assetUpload 支持"
          },
          {
            "assert": {
              "$and": [
                {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$coalesce": [
                            {
                              "$ref": "request.extra.audioVoice"
                            },
                            {
                              "$ref": "request.providerOptions.compshare-indextts.voice_id"
                            },
                            ""
                          ]
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$ne": [
                    {
                      "$lower": {
                        "$trim": {
                          "$coalesce": [
                            {
                              "$ref": "request.extra.audioVoice"
                            },
                            {
                              "$ref": "request.providerOptions.compshare-indextts.voice_id"
                            },
                            ""
                          ]
                        }
                      }
                    },
                    "alloy"
                  ]
                }
              ]
            },
            "message": "Compshare IndexTTS 必须填写有效的 preset 或 custom voice_id，不能使用 OpenAI 默认音色 alloy"
          },
          {
            "assert": {
              "$if": {
                "condition": {
                  "$eq": [
                    {
                      "$ref": "request.model"
                    },
                    "indextts2"
                  ]
                },
                "then": {
                  "$in": [
                    {
                      "$upper": {
                        "$coalesce": [
                          {
                            "$ref": "request.extra.audioLanguage"
                          },
                          "ZH"
                        ]
                      }
                    },
                    [
                      "ZH",
                      "EN"
                    ]
                  ]
                },
                "else": {
                  "$in": [
                    {
                      "$upper": {
                        "$coalesce": [
                          {
                            "$ref": "request.extra.audioLanguage"
                          },
                          "ZH"
                        ]
                      }
                    },
                    [
                      "ZH",
                      "EN",
                      "JA",
                      "ES",
                      "AR"
                    ]
                  ]
                }
              }
            },
            "message": "Compshare IndexTTS language 与所选模型不匹配"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.extra.audioSpeed"
                        }
                      }
                    },
                    0
                  ]
                },
                {
                  "$eq": [
                    {
                      "$toFloat": {
                        "$ref": "request.extra.audioSpeed"
                      }
                    },
                    0
                  ]
                },
                {
                  "$and": [
                    {
                      "$gte": [
                        {
                          "$toFloat": {
                            "$ref": "request.extra.audioSpeed"
                          }
                        },
                        0.5
                      ]
                    },
                    {
                      "$lte": [
                        {
                          "$toFloat": {
                            "$ref": "request.extra.audioSpeed"
                          }
                        },
                        2
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Compshare IndexTTS speed 必须在 0.5-2.0 之间"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/audio/v1/speech/jobs",
          "contentType": "application/json",
          "headers": {
            "Idempotency-Key": {
              "$ref": "request.extra.idempotencyKey"
            }
          },
          "body": {
            "model": {
              "$ref": "request.model"
            },
            "text": {
              "$ref": "request.prompt"
            },
            "language": {
              "$upper": {
                "$coalesce": [
                  {
                    "$ref": "request.extra.audioLanguage"
                  },
                  "ZH"
                ]
              }
            },
            "voice": {
              "source": {
                "$coalesce": [
                  {
                    "$ref": "request.providerOptions.compshare-indextts.voice_source"
                  },
                  "preset"
                ]
              },
              "voice_id": {
                "$coalesce": [
                  {
                    "$ref": "request.extra.audioVoice"
                  },
                  {
                    "$ref": "request.providerOptions.compshare-indextts.voice_id"
                  }
                ]
              }
            },
            "speed": {
              "$if": {
                "condition": {
                  "$gt": [
                    {
                      "$toFloat": {
                        "$ref": "request.extra.audioSpeed"
                      }
                    },
                    0
                  ]
                },
                "then": {
                  "$toFloat": {
                    "$ref": "request.extra.audioSpeed"
                  }
                },
                "else": 1
              }
            },
            "auto_emotion": {
              "$if": {
                "condition": {
                  "$gt": [
                    {
                      "$len": {
                        "$trim": {
                          "$ref": "request.extra.audioInstructions"
                        }
                      }
                    },
                    0
                  ]
                },
                "then": false,
                "else": {
                  "$coalesce": [
                    {
                      "$ref": "request.providerOptions.compshare-indextts.auto_emotion"
                    },
                    true
                  ]
                }
              }
            },
            "emotion_description": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$gt": [
                      {
                        "$len": {
                          "$trim": {
                            "$ref": "request.extra.audioInstructions"
                          }
                        }
                      },
                      0
                    ]
                  },
                  "then": {
                    "$ref": "request.extra.audioInstructions"
                  },
                  "else": {
                    "$ref": "request.providerOptions.compshare-indextts.emotion_description"
                  }
                }
              }
            },
            "emotion_strength": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.compshare-indextts.emotion_strength"
              }
            },
            "emotion_vector": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.compshare-indextts.emotion_vector"
              }
            },
            "emotion_vector_mode": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.compshare-indextts.emotion_vector_mode"
              }
            },
            "pronunciations": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.compshare-indextts.pronunciations"
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/audio/v1/speech/jobs/{{taskId}}"
        },
        "cancel": {
          "method": "POST",
          "path": "/audio/v1/speech/jobs/{{taskId}}/cancel"
        },
        "response": {
          "taskId": {
            "$coalesce": [
              {
                "$ref": "response.task.task_id"
              },
              {
                "$ref": "response.task_id"
              },
              {
                "$ref": "taskId"
              }
            ]
          },
          "status": {
            "$switch": {
              "cases": [
                {
                  "when": {
                    "$eq": [
                      {
                        "$ref": "response.task.status"
                      },
                      "queued"
                    ]
                  },
                  "then": "pending"
                },
                {
                  "when": {
                    "$eq": [
                      {
                        "$ref": "response.task.status"
                      },
                      "generating"
                    ]
                  },
                  "then": "processing"
                },
                {
                  "when": {
                    "$eq": [
                      {
                        "$ref": "response.task.status"
                      },
                      "succeeded"
                    ]
                  },
                  "then": "succeeded"
                },
                {
                  "when": {
                    "$eq": [
                      {
                        "$ref": "response.task.status"
                      },
                      "failed"
                    ]
                  },
                  "then": "failed"
                },
                {
                  "when": {
                    "$eq": [
                      {
                        "$ref": "response.task.status"
                      },
                      "cancelled"
                    ]
                  },
                  "then": "cancelled"
                }
              ],
              "default": {
                "$ref": "response.task.status"
              }
            }
          },
          "message": {
            "$coalesce": [
              {
                "$ref": "response.task.error_message"
              },
              {
                "$ref": "response.error.message"
              },
              {
                "$ref": "response.Message"
              },
              {
                "$ref": "response.message"
              }
            ]
          },
          "audios": {
            "$if": {
              "condition": {
                "$ref": "response.task.output_url"
              },
              "then": [
                {
                  "url": {
                    "$ref": "response.task.output_url"
                  },
                  "mimeType": "audio/wav"
                }
              ],
              "else": null
            }
          },
          "usage": {
            "model": {
              "$ref": "response.task.model"
            },
            "billable_characters": {
              "$ref": "response.task.billable_characters"
            },
            "point_cost": {
              "$ref": "response.task.point_cost"
            },
            "point_status": {
              "$ref": "response.task.point_status"
            },
            "output_size": {
              "$ref": "response.task.output_size"
            }
          },
          "resultEphemeral": true,
          "errorPaths": [
            "RetCode",
            "error.code",
            "error.type"
          ]
        }
      }
    ]
  }
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
