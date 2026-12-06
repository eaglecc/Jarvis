# Jarvis Cat 概念原型

## 来源

基于 `imgs/` 目录中的四张灰白虎斑小猫照片整理。保留的识别特征：

- 灰白配色和虎斑纹
- 额头明显的 M 形纹路
- 粉色大耳朵与耳内绒毛
- 白色口鼻、胸腹和爪子
- 深色环纹尾巴
- 半眯眼、趴卧、站立和休息姿态

## Jarvis 化设计

- 眼睛高光使用 Jarvis Mint `#BFF3DC`
- 项圈使用琥珀色 `#E6A34D`
- 身份牌使用珊瑚色 `#EF7C59`，保留字母 J
- 保持近似现有 Jarvis 的深色描边和柔和圆角
- 不用大面积机械装甲，避免失去真实小猫的亲近感

## 状态原型

| 文件 | 状态 | 用途 |
| --- | --- | --- |
| `sprites/idle.png` | 待机 | 桌面常驻、眨眼和呼吸 |
| `sprites/thinking.png` | 思考 | 模型请求进行中 |
| `sprites/speaking.png` | 说话 | 流式回复期间 |
| `sprites/sleeping.png` | 睡眠 | 长时间空闲 |
| `sprites/alert.png` | 警觉 | 新消息或错误提醒 |

## 重新生成

```powershell
.\design\cat-jarvis\generate-prototypes.ps1
```

生成结果：

```text
design/cat-jarvis/
  character-sheet.png
  sprites/
    idle.png
    thinking.png
    speaking.png
    sleeping.png
    alert.png
```

当前是静态设计原型，尚未替换生产环境的宠物窗口素材。
