# Jarvis Cat 半写实 2D 原型

该版本替代 Q 版方向，保留灰白虎斑小猫的真实识别特征，并采用更适合桌面宠物的半写实
二维插画风格。

## 设计原则

- 头部宽度约为肩宽的 72%，不使用大头大眼比例
- 杏仁眼、小瞳孔和真实猫科口鼻结构
- 细描边和柔和渐变，减少粗黑卡通轮廓
- 保留额头 M 纹、白胸、白爪、耳内粉色绒毛和环纹尾巴
- Jarvis 元素仅使用薄荷色眼神、琥珀项圈和珊瑚色 J 铭牌
- 不使用机械装甲或夸张光效

## 状态

| 文件 | 状态 |
| --- | --- |
| `sprites/standing.png` | 全身主形象，参考站立照片 |
| `sprites/idle.png` | 待机坐姿 |
| `sprites/thinking.png` | 视线向上的思考状态 |
| `sprites/speaking.png` | 小幅张口的说话状态 |
| `sprites/alert.png` | 耳朵抬起的警觉状态 |
| `sprites/sleeping.png` | 蜷卧睡眠状态 |

## 重新生成

```powershell
.\design\cat-jarvis-natural\generate-prototypes.ps1
```

当前图片是二维静态原型，不是可直接导入 Unity/Blender 的 3D 模型。
