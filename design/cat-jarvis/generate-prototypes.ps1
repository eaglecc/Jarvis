param(
  [string]$OutputDirectory = $PSScriptRoot
)

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing

$spriteDirectory = Join-Path $OutputDirectory "sprites"
New-Item -ItemType Directory -Path $spriteDirectory -Force | Out-Null

function New-RoundedPath {
  param(
    [float]$X,
    [float]$Y,
    [float]$Width,
    [float]$Height,
    [float]$Radius
  )

  $path = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $diameter = $Radius * 2
  $path.AddArc($X, $Y, $diameter, $diameter, 180, 90)
  $path.AddArc($X + $Width - $diameter, $Y, $diameter, $diameter, 270, 90)
  $path.AddArc(
    $X + $Width - $diameter,
    $Y + $Height - $diameter,
    $diameter,
    $diameter,
    0,
    90
  )
  $path.AddArc($X, $Y + $Height - $diameter, $diameter, $diameter, 90, 90)
  $path.CloseFigure()
  return $path
}

function New-RoundPen {
  param([System.Drawing.Color]$Color, [float]$Width)
  $pen = [System.Drawing.Pen]::new($Color, $Width)
  $pen.LineJoin = [System.Drawing.Drawing2D.LineJoin]::Round
  $pen.StartCap = [System.Drawing.Drawing2D.LineCap]::Round
  $pen.EndCap = [System.Drawing.Drawing2D.LineCap]::Round
  return $pen
}

function New-SpriteCanvas {
  $bitmap = [System.Drawing.Bitmap]::new(
    512,
    512,
    [System.Drawing.Imaging.PixelFormat]::Format32bppArgb
  )
  $graphics = [System.Drawing.Graphics]::FromImage($bitmap)
  $graphics.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
  $graphics.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
  $graphics.CompositingQuality = [System.Drawing.Drawing2D.CompositingQuality]::HighQuality
  $graphics.Clear([System.Drawing.Color]::Transparent)
  return @($bitmap, $graphics)
}

$ink = [System.Drawing.ColorTranslator]::FromHtml("#263733")
$furDark = [System.Drawing.ColorTranslator]::FromHtml("#687275")
$furMid = [System.Drawing.ColorTranslator]::FromHtml("#9AA4A6")
$furLight = [System.Drawing.ColorTranslator]::FromHtml("#C8CED0")
$cream = [System.Drawing.ColorTranslator]::FromHtml("#F8F4EA")
$white = [System.Drawing.ColorTranslator]::FromHtml("#FFFCF5")
$pink = [System.Drawing.ColorTranslator]::FromHtml("#E8A2A8")
$mint = [System.Drawing.ColorTranslator]::FromHtml("#BFF3DC")
$mintDark = [System.Drawing.ColorTranslator]::FromHtml("#47766A")
$amber = [System.Drawing.ColorTranslator]::FromHtml("#E6A34D")
$coral = [System.Drawing.ColorTranslator]::FromHtml("#EF7C59")

$outline = New-RoundPen -Color $ink -Width 13
$fineOutline = New-RoundPen -Color $ink -Width 7

function Draw-Collar {
  param($Graphics)
  $bandPen = New-RoundPen -Color $amber -Width 15
  $Graphics.DrawArc($bandPen, 165, 294, 182, 70, 20, 140)
  $Graphics.FillEllipse(
    [System.Drawing.SolidBrush]::new($coral),
    237,
    323,
    38,
    38
  )
  $Graphics.DrawEllipse(
    [System.Drawing.Pen]::new($ink, 6),
    237,
    323,
    38,
    38
  )
  $tagFont = [System.Drawing.Font]::new("Segoe UI", 15, [System.Drawing.FontStyle]::Bold)
  $format = [System.Drawing.StringFormat]::new()
  $format.Alignment = [System.Drawing.StringAlignment]::Center
  $format.LineAlignment = [System.Drawing.StringAlignment]::Center
  $Graphics.DrawString(
    "J",
    $tagFont,
    [System.Drawing.Brushes]::White,
    [System.Drawing.RectangleF]::new(235, 322, 42, 40),
    $format
  )
  $bandPen.Dispose()
  $tagFont.Dispose()
  $format.Dispose()
}

function Draw-Tail {
  param($Graphics)
  $tailPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $tailPath.AddBezier(354, 382, 460, 400, 470, 295, 425, 238)
  $Graphics.DrawPath((New-RoundPen -Color $ink -Width 54), $tailPath)
  $Graphics.DrawPath((New-RoundPen -Color $furMid -Width 38), $tailPath)
  $stripePen = New-RoundPen -Color $furDark -Width 12
  foreach ($stripe in @(
      @(432, 390, 462, 374),
      @(452, 340, 466, 315),
      @(448, 284, 439, 260)
    )) {
    $Graphics.DrawLine($stripePen, $stripe[0], $stripe[1], $stripe[2], $stripe[3])
  }
  $stripePen.Dispose()
  $tailPath.Dispose()
}

function Draw-Eyes {
  param($Graphics, [string]$Expression)

  if ($Expression -eq "sleeping") {
    $eyePen = New-RoundPen -Color $ink -Width 8
    $Graphics.DrawArc($eyePen, 179, 193, 46, 31, 12, 156)
    $Graphics.DrawArc($eyePen, 287, 193, 46, 31, 12, 156)
    $eyePen.Dispose()
    return
  }

  if ($Expression -eq "thinking") {
    $Graphics.DrawArc((New-RoundPen -Color $ink -Width 8), 177, 194, 49, 34, 15, 150)
  } else {
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($mint), 181, 178, 43, 56)
    $Graphics.DrawEllipse([System.Drawing.Pen]::new($mintDark, 5), 181, 178, 43, 56)
    $pupilY = if ($Expression -eq "thinking") { 183 } else { 190 }
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($ink), 195, $pupilY, 16, 31)
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 199, $pupilY + 4, 7, 10)
  }

  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($mint), 288, 178, 43, 56)
  $Graphics.DrawEllipse([System.Drawing.Pen]::new($mintDark, 5), 288, 178, 43, 56)
  $pupilY = if ($Expression -eq "thinking") { 181 } else { 190 }
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($ink), 301, $pupilY, 16, 31)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 305, $pupilY + 4, 7, 10)
}

function Draw-Head {
  param($Graphics, [string]$Expression, [float]$Rotation = 0)

  $state = $Graphics.Save()
  if ($Rotation -ne 0) {
    $Graphics.TranslateTransform(256, 212)
    $Graphics.RotateTransform($Rotation)
    $Graphics.TranslateTransform(-256, -212)
  }

  $leftEar = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $leftEar.AddPolygon([System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(124, 145),
      [System.Drawing.PointF]::new(116, 46),
      [System.Drawing.PointF]::new(205, 97)
    ))
  $rightEar = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $rightEar.AddPolygon([System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(388, 145),
      [System.Drawing.PointF]::new(396, 46),
      [System.Drawing.PointF]::new(307, 97)
    ))
  $Graphics.FillPath([System.Drawing.SolidBrush]::new($furMid), $leftEar)
  $Graphics.FillPath([System.Drawing.SolidBrush]::new($furMid), $rightEar)
  $Graphics.DrawPath($outline, $leftEar)
  $Graphics.DrawPath($outline, $rightEar)
  $Graphics.FillPolygon(
    [System.Drawing.SolidBrush]::new($pink),
    [System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(137, 124),
      [System.Drawing.PointF]::new(132, 69),
      [System.Drawing.PointF]::new(184, 100)
    )
  )
  $Graphics.FillPolygon(
    [System.Drawing.SolidBrush]::new($pink),
    [System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(375, 124),
      [System.Drawing.PointF]::new(380, 69),
      [System.Drawing.PointF]::new(328, 100)
    )
  )
  $leftEar.Dispose()
  $rightEar.Dispose()

  $headPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $headPath.AddEllipse(112, 78, 288, 270)
  $Graphics.FillPath([System.Drawing.SolidBrush]::new($white), $headPath)

  $clip = $Graphics.Save()
  $Graphics.SetClip($headPath)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($furMid), 88, 54, 336, 178)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($furLight), 93, 65, 326, 130)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($cream), 176, 198, 160, 112)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 190, 210, 132, 88)
  $Graphics.Restore($clip)

  $stripePen = New-RoundPen -Color $furDark -Width 11
  $Graphics.DrawArc($stripePen, 208, 84, 44, 68, 75, 115)
  $Graphics.DrawArc($stripePen, 256, 75, 44, 72, 95, 115)
  $Graphics.DrawArc($stripePen, 303, 84, 44, 68, 95, 115)
  $Graphics.DrawLine($stripePen, 173, 119, 188, 134)
  $Graphics.DrawLine($stripePen, 338, 119, 324, 134)
  $stripePen.Dispose()

  $Graphics.DrawPath($outline, $headPath)
  Draw-Eyes -Graphics $Graphics -Expression $Expression

  $noseBrush = [System.Drawing.SolidBrush]::new($pink)
  $Graphics.FillPolygon(
    $noseBrush,
    [System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(244, 248),
      [System.Drawing.PointF]::new(268, 248),
      [System.Drawing.PointF]::new(256, 259)
    )
  )

  $mouthPen = New-RoundPen -Color $ink -Width 5
  if ($Expression -eq "speaking") {
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($pink), 239, 263, 34, 29)
    $Graphics.DrawEllipse([System.Drawing.Pen]::new($ink, 5), 239, 263, 34, 29)
  } else {
    $Graphics.DrawArc($mouthPen, 238, 255, 18, 18, 5, 90)
    $Graphics.DrawArc($mouthPen, 256, 255, 18, 18, 85, 90)
  }
  $mouthPen.Dispose()

  $whiskerPen = New-RoundPen -Color $ink -Width 3
  foreach ($line in @(
      @(203, 258, 149, 249),
      @(203, 269, 146, 272),
      @(309, 258, 363, 249),
      @(309, 269, 366, 272)
    )) {
    $Graphics.DrawLine($whiskerPen, $line[0], $line[1], $line[2], $line[3])
  }
  $whiskerPen.Dispose()
  $headPath.Dispose()
  $noseBrush.Dispose()
  $Graphics.Restore($state)
}

function Draw-FrontPaws {
  param($Graphics)
  foreach ($x in @(190, 273)) {
    $paw = New-RoundedPath -X $x -Y 350 -Width 49 -Height 93 -Radius 23
    $Graphics.FillPath([System.Drawing.SolidBrush]::new($white), $paw)
    $Graphics.DrawPath($fineOutline, $paw)
    $paw.Dispose()
  }
}

function Draw-SittingCat {
  param($Graphics, [string]$Expression)
  $Graphics.FillEllipse(
    [System.Drawing.SolidBrush]::new([System.Drawing.Color]::FromArgb(30, $ink)),
    124,
    421,
    264,
    52
  )
  Draw-Tail -Graphics $Graphics

  $bodyPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $bodyPath.AddEllipse(148, 254, 216, 208)
  $Graphics.FillPath([System.Drawing.SolidBrush]::new($furMid), $bodyPath)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($furLight), 159, 280, 194, 164)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($cream), 181, 309, 150, 135)
  $Graphics.DrawPath($outline, $bodyPath)

  foreach ($point in @(
      @(177, 306, 214, 300),
      @(176, 335, 216, 324),
      @(158, 363, 198, 350)
    )) {
    $Graphics.DrawLine((New-RoundPen -Color $furDark -Width 9), $point[0], $point[1], $point[2], $point[3])
  }

  foreach ($x in @(152, 303)) {
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), $x, 398, 62, 36)
    $Graphics.DrawEllipse([System.Drawing.Pen]::new($ink, 6), $x, 398, 62, 36)
  }

  Draw-Collar -Graphics $Graphics
  Draw-FrontPaws -Graphics $Graphics
  $rotation = if ($Expression -eq "thinking") { -7 } else { 0 }
  Draw-Head -Graphics $Graphics -Expression $Expression -Rotation $rotation

  if ($Expression -eq "thinking") {
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 296, 268, 58, 78)
    $Graphics.DrawEllipse([System.Drawing.Pen]::new($ink, 7), 296, 268, 58, 78)
  }
  if ($Expression -eq "speaking") {
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($mint), 386, 238, 24, 24)
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($amber), 414, 213, 15, 15)
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($coral), 424, 250, 10, 10)
  }
  $bodyPath.Dispose()
}

function Draw-SleepingCat {
  param($Graphics)
  $Graphics.FillEllipse(
    [System.Drawing.SolidBrush]::new([System.Drawing.Color]::FromArgb(30, $ink)),
    85,
    354,
    342,
    58
  )

  $tailPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $tailPath.AddBezier(348, 330, 451, 312, 443, 228, 376, 210)
  $Graphics.DrawPath((New-RoundPen -Color $ink -Width 45), $tailPath)
  $Graphics.DrawPath((New-RoundPen -Color $furMid -Width 31), $tailPath)

  $body = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $body.AddEllipse(95, 220, 337, 177)
  $Graphics.FillPath([System.Drawing.SolidBrush]::new($furMid), $body)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 128, 255, 250, 126)
  $Graphics.DrawPath($outline, $body)

  $stripePen = New-RoundPen -Color $furDark -Width 10
  foreach ($line in @(
      @(169, 238, 181, 276),
      @(212, 230, 222, 272),
      @(255, 228, 264, 270),
      @(299, 232, 308, 271)
    )) {
    $Graphics.DrawLine($stripePen, $line[0], $line[1], $line[2], $line[3])
  }
  $stripePen.Dispose()

  $state = $Graphics.Save()
  $Graphics.TranslateTransform(152, 258)
  $Graphics.RotateTransform(-18)
  $Graphics.TranslateTransform(-152, -258)
  Draw-Head -Graphics $Graphics -Expression "sleeping" -Rotation 0
  $Graphics.Restore($state)

  $zFont = [System.Drawing.Font]::new("Segoe UI", 31, [System.Drawing.FontStyle]::Bold)
  $Graphics.DrawString("z", $zFont, [System.Drawing.Brushes]::SteelBlue, 407, 178)
  $Graphics.DrawString("z", $zFont, [System.Drawing.Brushes]::SteelBlue, 441, 143)
  $zFont.Dispose()
  $body.Dispose()
  $tailPath.Dispose()
}

function Draw-AlertCat {
  param($Graphics)
  $Graphics.FillEllipse(
    [System.Drawing.SolidBrush]::new([System.Drawing.Color]::FromArgb(28, $ink)),
    139,
    424,
    234,
    45
  )

  $tailPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $tailPath.AddBezier(358, 360, 450, 360, 443, 214, 408, 143)
  $Graphics.DrawPath((New-RoundPen -Color $ink -Width 48), $tailPath)
  $Graphics.DrawPath((New-RoundPen -Color $furMid -Width 33), $tailPath)

  $bodyPath = New-RoundedPath -X 182 -Y 252 -Width 150 -Height 190 -Radius 65
  $Graphics.FillPath([System.Drawing.SolidBrush]::new($furMid), $bodyPath)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 195, 287, 124, 137)
  $Graphics.DrawPath($outline, $bodyPath)

  foreach ($x in @(169, 295)) {
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), $x, 387, 53, 73)
    $Graphics.DrawEllipse([System.Drawing.Pen]::new($ink, 7), $x, 387, 53, 73)
  }
  Draw-Collar -Graphics $Graphics
  Draw-Head -Graphics $Graphics -Expression "alert" -Rotation 0

  $sparkPen = New-RoundPen -Color $mintDark -Width 5
  $Graphics.DrawArc($sparkPen, 389, 104, 43, 43, 205, 130)
  $Graphics.DrawArc($sparkPen, 421, 77, 28, 28, 205, 130)
  $sparkPen.Dispose()
  $bodyPath.Dispose()
  $tailPath.Dispose()
}

function Save-Sprite {
  param([string]$Name, [string]$Pose)
  $canvas = New-SpriteCanvas
  $bitmap = $canvas[0]
  $graphics = $canvas[1]
  switch ($Pose) {
    "sleeping" { Draw-SleepingCat -Graphics $graphics }
    "alert" { Draw-AlertCat -Graphics $graphics }
    default { Draw-SittingCat -Graphics $graphics -Expression $Pose }
  }
  $path = Join-Path $spriteDirectory "$Name.png"
  $bitmap.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
  $graphics.Dispose()
  $bitmap.Dispose()
  return $path
}

$sprites = @(
  @{ Name = "idle"; Label = "待机 / Idle"; Pose = "idle" },
  @{ Name = "thinking"; Label = "思考 / Thinking"; Pose = "thinking" },
  @{ Name = "speaking"; Label = "说话 / Speaking"; Pose = "speaking" },
  @{ Name = "sleeping"; Label = "睡眠 / Sleeping"; Pose = "sleeping" },
  @{ Name = "alert"; Label = "警觉 / Alert"; Pose = "alert" }
)

foreach ($sprite in $sprites) {
  $sprite.Path = Save-Sprite -Name $sprite.Name -Pose $sprite.Pose
}

$sheet = [System.Drawing.Bitmap]::new(1800, 1200)
$sheetGraphics = [System.Drawing.Graphics]::FromImage($sheet)
$sheetGraphics.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
$sheetGraphics.TextRenderingHint = [System.Drawing.Text.TextRenderingHint]::AntiAliasGridFit
$sheetGraphics.Clear([System.Drawing.ColorTranslator]::FromHtml("#F3EEE5"))

$titleFont = [System.Drawing.Font]::new("Microsoft YaHei UI", 46, [System.Drawing.FontStyle]::Bold)
$subtitleFont = [System.Drawing.Font]::new("Microsoft YaHei UI", 19)
$labelFont = [System.Drawing.Font]::new("Microsoft YaHei UI", 18, [System.Drawing.FontStyle]::Bold)
$smallFont = [System.Drawing.Font]::new("Microsoft YaHei UI", 14)

$sheetGraphics.DrawString("JARVIS CAT / 概念原型 01", $titleFont, [System.Drawing.Brushes]::DarkSlateGray, 72, 48)
$sheetGraphics.DrawString(
  "灰白虎斑 · 大耳 · 额头 M 纹 · 白口鼻与胸腹 · 环纹尾巴 · Jarvis Mint 眼睛",
  $subtitleFont,
  [System.Drawing.Brushes]::SlateGray,
  76,
  122
)

for ($index = 0; $index -lt $sprites.Count; $index++) {
  $x = 68 + ($index * 340)
  $card = New-RoundedPath -X $x -Y 205 -Width 300 -Height 500 -Radius 28
  $sheetGraphics.FillPath(
    [System.Drawing.SolidBrush]::new([System.Drawing.Color]::FromArgb(20, $ink)),
    (New-RoundedPath -X ($x + 4) -Y 214 -Width 300 -Height 500 -Radius 28)
  )
  $sheetGraphics.FillPath([System.Drawing.SolidBrush]::new($white), $card)
  $sheetGraphics.DrawPath([System.Drawing.Pen]::new([System.Drawing.Color]::FromArgb(30, $ink), 2), $card)
  $image = [System.Drawing.Image]::FromFile($sprites[$index].Path)
  $sheetGraphics.DrawImage($image, $x + 25, 225, 250, 250)
  $sheetGraphics.DrawString($sprites[$index].Label, $labelFont, [System.Drawing.Brushes]::DarkSlateGray, $x + 25, 505)
  $hint = switch ($sprites[$index].Name) {
    "idle" { "正面坐姿；呼吸和眨眼" }
    "thinking" { "歪头、单爪靠近下巴" }
    "speaking" { "张口与薄荷色语气点" }
    "sleeping" { "参考照片的蜷卧姿态" }
    "alert" { "参考站立照片，竖直尾巴" }
  }
  $sheetGraphics.DrawString($hint, $smallFont, [System.Drawing.Brushes]::SlateGray, $x + 25, 552)
  $image.Dispose()
  $card.Dispose()
}

$paletteY = 775
$sheetGraphics.DrawString("核心色板", $labelFont, [System.Drawing.Brushes]::DarkSlateGray, 76, $paletteY - 55)
$palette = @(
  @{ Name = "墨线"; Hex = "#263733"; Color = $ink },
  @{ Name = "虎斑"; Hex = "#7D878A"; Color = $furDark },
  @{ Name = "软灰"; Hex = "#AAB2B4"; Color = $furMid },
  @{ Name = "奶白"; Hex = "#F8F4EA"; Color = $cream },
  @{ Name = "猫粉"; Hex = "#E8A2A8"; Color = $pink },
  @{ Name = "Jarvis Mint"; Hex = "#BFF3DC"; Color = $mint },
  @{ Name = "琥珀"; Hex = "#E6A34D"; Color = $amber }
)
for ($index = 0; $index -lt $palette.Count; $index++) {
  $x = 76 + ($index * 225)
  $brush = [System.Drawing.SolidBrush]::new($palette[$index].Color)
  $sheetGraphics.FillEllipse($brush, $x, $paletteY, 64, 64)
  $sheetGraphics.DrawEllipse([System.Drawing.Pen]::new($ink, 3), $x, $paletteY, 64, 64)
  $sheetGraphics.DrawString($palette[$index].Name, $smallFont, [System.Drawing.Brushes]::DarkSlateGray, $x - 8, $paletteY + 78)
  $sheetGraphics.DrawString($palette[$index].Hex, $smallFont, [System.Drawing.Brushes]::SlateGray, $x - 8, $paletteY + 101)
  $brush.Dispose()
}

$notes = @(
  "设计原则：保留真实小猫识别点，不加入大面积机械结构。",
  "Jarvis 连接点：薄荷色眼神高光、琥珀项圈、珊瑚色 J 铭牌。",
  "小尺寸策略：头身比约 1:1.1，减少毛流细节；眉毛、鼻、尾纹保持高对比。",
  "动画建议：待机呼吸 2.8s；思考歪头 3.2s；说话嘴部 360ms；睡眠尾部缓慢摆动。"
)
$noteY = 940
foreach ($note in $notes) {
  $sheetGraphics.DrawString($note, $smallFont, [System.Drawing.Brushes]::SlateGray, 78, $noteY)
  $noteY += 43
}

$sheetPath = Join-Path $OutputDirectory "character-sheet.png"
$sheet.Save($sheetPath, [System.Drawing.Imaging.ImageFormat]::Png)

$titleFont.Dispose()
$subtitleFont.Dispose()
$labelFont.Dispose()
$smallFont.Dispose()
$sheetGraphics.Dispose()
$sheet.Dispose()
$outline.Dispose()
$fineOutline.Dispose()

Write-Output "Generated character sheet: $sheetPath"
foreach ($sprite in $sprites) {
  Write-Output "Generated sprite: $($sprite.Path)"
}
