param(
  [string]$OutputDirectory = $PSScriptRoot
)

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing

$spriteDirectory = Join-Path $OutputDirectory "sprites"
New-Item -ItemType Directory -Path $spriteDirectory -Force | Out-Null

function New-RoundedPath {
  param([float]$X, [float]$Y, [float]$Width, [float]$Height, [float]$Radius)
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

function New-Gradient {
  param(
    [float]$X,
    [float]$Y,
    [float]$Width,
    [float]$Height,
    [string]$Start,
    [string]$End,
    [float]$Angle = 90
  )
  $startColor = [System.Drawing.ColorTranslator]::FromHtml($Start)
  $endColor = [System.Drawing.ColorTranslator]::FromHtml($End)
  return [System.Drawing.Drawing2D.LinearGradientBrush]::new(
    [System.Drawing.RectangleF]::new($X, $Y, $Width, $Height),
    $startColor,
    $endColor,
    $Angle
  )
}

function New-RoundPen {
  param([System.Drawing.Color]$Color, [float]$Width)
  $pen = [System.Drawing.Pen]::new($Color, $Width)
  $pen.LineJoin = [System.Drawing.Drawing2D.LineJoin]::Round
  $pen.StartCap = [System.Drawing.Drawing2D.LineCap]::Round
  $pen.EndCap = [System.Drawing.Drawing2D.LineCap]::Round
  return $pen
}

function New-Canvas {
  $bitmap = [System.Drawing.Bitmap]::new(
    640,
    800,
    [System.Drawing.Imaging.PixelFormat]::Format32bppArgb
  )
  $graphics = [System.Drawing.Graphics]::FromImage($bitmap)
  $graphics.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
  $graphics.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
  $graphics.CompositingQuality = [System.Drawing.Drawing2D.CompositingQuality]::HighQuality
  $graphics.TextRenderingHint = [System.Drawing.Text.TextRenderingHint]::AntiAliasGridFit
  $graphics.Clear([System.Drawing.Color]::Transparent)
  return @($bitmap, $graphics)
}

$ink = [System.Drawing.ColorTranslator]::FromHtml("#31383A")
$inkSoft = [System.Drawing.ColorTranslator]::FromHtml("#465054")
$furDark = [System.Drawing.ColorTranslator]::FromHtml("#667174")
$furMid = [System.Drawing.ColorTranslator]::FromHtml("#929C9F")
$furLight = [System.Drawing.ColorTranslator]::FromHtml("#C2C8C9")
$white = [System.Drawing.ColorTranslator]::FromHtml("#F7F3EB")
$cream = [System.Drawing.ColorTranslator]::FromHtml("#FCF8F0")
$pink = [System.Drawing.ColorTranslator]::FromHtml("#D99A9D")
$mint = [System.Drawing.ColorTranslator]::FromHtml("#9ECDBF")
$mintLight = [System.Drawing.ColorTranslator]::FromHtml("#C8EDE0")
$amber = [System.Drawing.ColorTranslator]::FromHtml("#C88A43")
$coral = [System.Drawing.ColorTranslator]::FromHtml("#C96D56")

$outline = New-RoundPen -Color $ink -Width 6
$detailPen = New-RoundPen -Color $inkSoft -Width 3

function Draw-SoftShadow {
  param($Graphics)
  $shadow = [System.Drawing.SolidBrush]::new(
    [System.Drawing.Color]::FromArgb(35, 55, 60, 61)
  )
  $Graphics.FillEllipse($shadow, 120, 720, 400, 55)
  $shadow.Dispose()
}

function Draw-Tail {
  param($Graphics)
  $tailPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $tailPath.AddBezier(407, 620, 560, 655, 586, 475, 507, 407)
  $tailBrush = New-Gradient -X 400 -Y 390 -Width 190 -Height 280 -Start "#AAB2B3" -End "#697477" -Angle 65
  $tailPen = [System.Drawing.Pen]::new($tailBrush, 58)
  $tailPen.StartCap = [System.Drawing.Drawing2D.LineCap]::Round
  $tailPen.EndCap = [System.Drawing.Drawing2D.LineCap]::Round
  $Graphics.DrawPath($tailPen, $tailPath)

  $stripeBrush = [System.Drawing.SolidBrush]::new(
    [System.Drawing.Color]::FromArgb(210, $furDark)
  )
  foreach ($stripe in @(
      @(540, 590, 568, 555),
      @(566, 524, 577, 486),
      @(550, 458, 536, 428)
    )) {
    $Graphics.FillEllipse($stripeBrush, $stripe[0], $stripe[1], 30, 12)
  }
  $stripeBrush.Dispose()
  $tailPen.Dispose()
  $tailBrush.Dispose()
  $tailPath.Dispose()
}

function Draw-Collar {
  param($Graphics)
  $collarPen = New-RoundPen -Color $amber -Width 10
  $Graphics.DrawArc($collarPen, 222, 397, 196, 52, 18, 144)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($coral), 299, 427, 43, 43)
  $Graphics.DrawEllipse([System.Drawing.Pen]::new($ink, 3), 299, 427, 43, 43)
  $font = [System.Drawing.Font]::new("Segoe UI", 17, [System.Drawing.FontStyle]::Bold)
  $format = [System.Drawing.StringFormat]::new()
  $format.Alignment = [System.Drawing.StringAlignment]::Center
  $format.LineAlignment = [System.Drawing.StringAlignment]::Center
  $Graphics.DrawString(
    "J",
    $font,
    [System.Drawing.Brushes]::White,
    [System.Drawing.RectangleF]::new(296, 426, 49, 45),
    $format
  )
  $font.Dispose()
  $format.Dispose()
  $collarPen.Dispose()
}

function Draw-Head {
  param(
    $Graphics,
    [string]$Expression,
    [float]$Rotation = 0,
    [float]$OffsetX = 0,
    [float]$OffsetY = 0
  )
  $state = $Graphics.Save()
  if ($OffsetX -ne 0 -or $OffsetY -ne 0) {
    $Graphics.TranslateTransform($OffsetX, $OffsetY)
  }
  if ($Rotation -ne 0) {
    $Graphics.TranslateTransform(320, 290)
    $Graphics.RotateTransform($Rotation)
    $Graphics.TranslateTransform(-320, -290)
  }

  $leftEar = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $leftEar.AddPolygon([System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(206, 226),
      [System.Drawing.PointF]::new(214, 115),
      [System.Drawing.PointF]::new(287, 192)
    ))
  $rightEar = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $rightEar.AddPolygon([System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(434, 226),
      [System.Drawing.PointF]::new(426, 115),
      [System.Drawing.PointF]::new(353, 192)
    ))
  $earGradient = New-Gradient -X 200 -Y 110 -Width 240 -Height 140 -Start "#AAB2B3" -End "#737E81" -Angle 80
  $Graphics.FillPath($earGradient, $leftEar)
  $Graphics.FillPath($earGradient, $rightEar)
  $Graphics.DrawPath((New-RoundPen -Color $ink -Width 5), $leftEar)
  $Graphics.DrawPath((New-RoundPen -Color $ink -Width 5), $rightEar)
  $pinkBrush = [System.Drawing.SolidBrush]::new($pink)
  $Graphics.FillPolygon($pinkBrush, [System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(222, 208),
      [System.Drawing.PointF]::new(226, 142),
      [System.Drawing.PointF]::new(274, 194)
    ))
  $Graphics.FillPolygon($pinkBrush, [System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(418, 208),
      [System.Drawing.PointF]::new(414, 142),
      [System.Drawing.PointF]::new(366, 194)
    ))

  $headPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $headPath.AddBezier(199, 249, 205, 164, 253, 138, 320, 138)
  $headPath.AddBezier(320, 138, 387, 138, 435, 164, 441, 249)
  $headPath.AddBezier(441, 249, 438, 337, 398, 388, 320, 393)
  $headPath.AddBezier(320, 393, 242, 388, 202, 337, 199, 249)
  $headPath.CloseFigure()

  $headGradient = New-Gradient -X 190 -Y 130 -Width 260 -Height 270 -Start "#D1D5D5" -End "#8C9698" -Angle 70
  $Graphics.FillPath($headGradient, $headPath)

  $clip = $Graphics.Save()
  $Graphics.SetClip($headPath)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 212, 248, 216, 160)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($cream), 251, 298, 138, 105)

  $cheekShade = [System.Drawing.SolidBrush]::new(
    [System.Drawing.Color]::FromArgb(28, $furDark)
  )
  $Graphics.FillEllipse($cheekShade, 180, 258, 72, 122)
  $Graphics.FillEllipse($cheekShade, 388, 258, 72, 122)
  $cheekShade.Dispose()
  $Graphics.Restore($clip)

  $stripeBrush = [System.Drawing.SolidBrush]::new($furDark)
  foreach ($stripe in @(
      @(278, 156, 34, 66),
      @(308, 146, 32, 75),
      @(338, 156, 32, 66),
      @(245, 181, 49, 18),
      @(365, 181, 49, 18)
    )) {
    $Graphics.FillEllipse($stripeBrush, $stripe[0], $stripe[1], $stripe[2], $stripe[3])
  }
  $stripeBrush.Dispose()
  $Graphics.DrawPath((New-RoundPen -Color $ink -Width 5), $headPath)

  $eyeLine = New-RoundPen -Color $ink -Width 3
  if ($Expression -eq "sleeping") {
    $Graphics.DrawArc($eyeLine, 255, 270, 44, 22, 10, 160)
    $Graphics.DrawArc($eyeLine, 341, 270, 44, 22, 10, 160)
  } else {
    foreach ($eye in @(
        @{ X = 269; Y = 272 },
        @{ X = 347; Y = 272 }
      )) {
      $Graphics.FillEllipse(
        (New-Gradient -X $eye.X -Y $eye.Y -Width 46 -Height 31 -Start "#C8E8DE" -End "#7CAA9D" -Angle 90),
        $eye.X,
        $eye.Y,
        46,
        31
      )
      $Graphics.DrawEllipse($eyeLine, $eye.X, $eye.Y, 46, 31)
      $pupilY = if ($Expression -eq "thinking") { $eye.Y + 3 } else { $eye.Y + 7 }
      $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($ink), $eye.X + 19, $pupilY, 9, 18)
      $Graphics.FillEllipse(
        [System.Drawing.SolidBrush]::new($mintLight),
        $eye.X + 22,
        $pupilY + 3,
        4,
        5
      )
    }
  }
  $eyeLine.Dispose()

  $Graphics.FillPolygon(
    [System.Drawing.SolidBrush]::new($pink),
    [System.Drawing.PointF[]]@(
      [System.Drawing.PointF]::new(310, 319),
      [System.Drawing.PointF]::new(336, 319),
      [System.Drawing.PointF]::new(323, 330)
    )
  )
  $mouthPen = New-RoundPen -Color $inkSoft -Width 3
  if ($Expression -eq "speaking") {
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($pink), 308, 331, 30, 23)
    $Graphics.DrawEllipse([System.Drawing.Pen]::new($inkSoft, 3), 308, 331, 30, 23)
  } else {
    $Graphics.DrawArc($mouthPen, 303, 326, 20, 14, 5, 90)
    $Graphics.DrawArc($mouthPen, 323, 326, 20, 14, 85, 90)
  }
  $mouthPen.Dispose()

  $whiskerPen = New-RoundPen -Color ([System.Drawing.Color]::FromArgb(155, $inkSoft)) -Width 2
  foreach ($line in @(
      @(250, 330, 197, 321),
      @(249, 340, 190, 341),
      @(396, 330, 449, 321),
      @(397, 340, 456, 341)
    )) {
    $Graphics.DrawLine($whiskerPen, $line[0], $line[1], $line[2], $line[3])
  }
  $whiskerPen.Dispose()
  $headPath.Dispose()
  $headGradient.Dispose()
  $earGradient.Dispose()
  $leftEar.Dispose()
  $rightEar.Dispose()
  $pinkBrush.Dispose()
  $Graphics.Restore($state)
}

function Draw-SittingCat {
  param($Graphics, [string]$Expression)
  Draw-SoftShadow -Graphics $Graphics
  Draw-Tail -Graphics $Graphics

  $bodyPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $bodyPath.AddBezier(193, 392, 148, 455, 160, 688, 225, 722)
  $bodyPath.AddBezier(225, 722, 272, 748, 371, 748, 419, 721)
  $bodyPath.AddBezier(419, 721, 482, 684, 489, 453, 447, 392)
  $bodyPath.AddBezier(447, 392, 400, 424, 240, 424, 193, 392)
  $bodyPath.CloseFigure()
  $bodyGradient = New-Gradient -X 150 -Y 390 -Width 350 -Height 360 -Start "#C8CDCE" -End "#7B8689" -Angle 75
  $Graphics.FillPath($bodyGradient, $bodyPath)

  $clip = $Graphics.Save()
  $Graphics.SetClip($bodyPath)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 238, 450, 172, 267)
  $sideShade = [System.Drawing.SolidBrush]::new(
    [System.Drawing.Color]::FromArgb(34, $furDark)
  )
  $Graphics.FillEllipse($sideShade, 145, 490, 92, 217)
  $Graphics.FillEllipse($sideShade, 415, 478, 84, 226)
  $sideShade.Dispose()
  $Graphics.Restore($clip)
  $Graphics.DrawPath((New-RoundPen -Color $ink -Width 5), $bodyPath)

  $stripeBrush = [System.Drawing.SolidBrush]::new(
    [System.Drawing.Color]::FromArgb(210, $furDark)
  )
  foreach ($stripe in @(
      @(201, 450, 54, 16),
      @(187, 485, 62, 15),
      @(184, 520, 57, 14),
      @(442, 454, 47, 15),
      @(450, 490, 42, 14)
    )) {
    $Graphics.FillEllipse($stripeBrush, $stripe[0], $stripe[1], $stripe[2], $stripe[3])
  }
  $stripeBrush.Dispose()

  foreach ($foot in @(
      @(188, 686, 112, 54),
      @(340, 686, 112, 54)
    )) {
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), $foot[0], $foot[1], $foot[2], $foot[3])
    $Graphics.DrawEllipse([System.Drawing.Pen]::new($ink, 4), $foot[0], $foot[1], $foot[2], $foot[3])
  }

  foreach ($legX in @(270, 335)) {
    $legPath = New-RoundedPath -X $legX -Y 500 -Width 45 -Height 222 -Radius 22
    $Graphics.FillPath([System.Drawing.SolidBrush]::new($cream), $legPath)
    $Graphics.DrawPath($detailPen, $legPath)
    $legPath.Dispose()
  }

  Draw-Collar -Graphics $Graphics
  $rotation = if ($Expression -eq "thinking") { -5 } else { 0 }
  Draw-Head -Graphics $Graphics -Expression $Expression -Rotation $rotation

  if ($Expression -eq "alert") {
    $earLine = New-RoundPen -Color $ink -Width 3
    $Graphics.DrawArc($earLine, 221, 170, 44, 45, 205, 125)
    $Graphics.DrawArc($earLine, 375, 170, 44, 45, 210, 125)
    $earLine.Dispose()
  }

  $bodyGradient.Dispose()
  $bodyPath.Dispose()
}

function Draw-SleepingCat {
  param($Graphics)
  Draw-SoftShadow -Graphics $Graphics

  $tailPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $tailPath.AddBezier(430, 620, 555, 595, 552, 453, 465, 432)
  $tailBrush = New-Gradient -X 420 -Y 420 -Width 150 -Height 220 -Start "#AAB2B3" -End "#6F7A7D" -Angle 65
  $tailPen = [System.Drawing.Pen]::new($tailBrush, 54)
  $tailPen.StartCap = [System.Drawing.Drawing2D.LineCap]::Round
  $tailPen.EndCap = [System.Drawing.Drawing2D.LineCap]::Round
  $Graphics.DrawPath($tailPen, $tailPath)

  $bodyPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $bodyPath.AddEllipse(125, 405, 395, 270)
  $bodyGradient = New-Gradient -X 110 -Y 390 -Width 410 -Height 300 -Start "#B8BFC0" -End "#798487" -Angle 30
  $Graphics.FillPath($bodyGradient, $bodyPath)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 190, 480, 257, 162)
  $Graphics.DrawPath((New-RoundPen -Color $ink -Width 5), $bodyPath)

  $stripeBrush = [System.Drawing.SolidBrush]::new(
    [System.Drawing.Color]::FromArgb(210, $furDark)
  )
  foreach ($stripe in @(
      @(238, 428, 54, 17),
      @(292, 419, 54, 17),
      @(346, 424, 50, 16),
      @(400, 445, 42, 15)
    )) {
    $Graphics.FillEllipse($stripeBrush, $stripe[0], $stripe[1], $stripe[2], $stripe[3])
  }
  $stripeBrush.Dispose()

  Draw-Head -Graphics $Graphics -Expression "sleeping" -Rotation -9 -OffsetX 45 -OffsetY 72

  $bodyGradient.Dispose()
  $bodyPath.Dispose()
  $tailPen.Dispose()
  $tailBrush.Dispose()
  $tailPath.Dispose()
}

function Draw-StandingCat {
  param($Graphics)
  Draw-SoftShadow -Graphics $Graphics

  $tailPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $tailPath.AddBezier(470, 505, 575, 485, 592, 254, 535, 170)
  $tailBrush = New-Gradient -X 465 -Y 160 -Width 130 -Height 355 -Start "#ABB3B4" -End "#657174" -Angle 80
  $tailPen = [System.Drawing.Pen]::new($tailBrush, 52)
  $tailPen.StartCap = [System.Drawing.Drawing2D.LineCap]::Round
  $tailPen.EndCap = [System.Drawing.Drawing2D.LineCap]::Round
  $Graphics.DrawPath($tailPen, $tailPath)
  $stripeBrush = [System.Drawing.SolidBrush]::new(
    [System.Drawing.Color]::FromArgb(205, $furDark)
  )
  foreach ($stripe in @(
      @(552, 456, 575, 428),
      @(574, 382, 590, 351),
      @(573, 306, 580, 276),
      @(555, 235, 550, 211)
    )) {
    $Graphics.FillEllipse($stripeBrush, $stripe[0], $stripe[1], 28, 11)
  }
  $stripeBrush.Dispose()

  $bodyPath = [System.Drawing.Drawing2D.GraphicsPath]::new()
  $bodyPath.AddBezier(194, 355, 142, 418, 151, 624, 221, 676)
  $bodyPath.AddBezier(221, 676, 280, 713, 434, 712, 487, 661)
  $bodyPath.AddBezier(487, 661, 541, 607, 518, 424, 458, 343)
  $bodyPath.AddBezier(458, 343, 403, 380, 249, 386, 194, 355)
  $bodyPath.CloseFigure()
  $bodyGradient = New-Gradient -X 140 -Y 340 -Width 410 -Height 380 -Start "#C5CBCC" -End "#758083" -Angle 20
  $Graphics.FillPath($bodyGradient, $bodyPath)

  $clip = $Graphics.Save()
  $Graphics.SetClip($bodyPath)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($white), 215, 462, 185, 226)
  $bodyShade = [System.Drawing.SolidBrush]::new(
    [System.Drawing.Color]::FromArgb(30, $furDark)
  )
  $Graphics.FillEllipse($bodyShade, 430, 390, 125, 270)
  $Graphics.Restore($clip)
  $Graphics.DrawPath((New-RoundPen -Color $ink -Width 5), $bodyPath)

  $stripeBrush = [System.Drawing.SolidBrush]::new(
    [System.Drawing.Color]::FromArgb(205, $furDark)
  )
  foreach ($stripe in @(
      @(223, 383, 62, 17),
      @(254, 421, 57, 15),
      @(276, 462, 48, 14),
      @(449, 392, 45, 15)
    )) {
    $Graphics.FillEllipse($stripeBrush, $stripe[0], $stripe[1], $stripe[2], $stripe[3])
  }
  $stripeBrush.Dispose()

  $farLeg = New-RoundedPath -X 235 -Y 584 -Width 58 -Height 184 -Radius 28
  $nearLeg = New-RoundedPath -X 309 -Y 574 -Width 65 -Height 194 -Radius 31
  $hindLeg = New-RoundedPath -X 414 -Y 560 -Width 73 -Height 203 -Radius 34
  foreach ($leg in @($farLeg, $nearLeg, $hindLeg)) {
    $Graphics.FillPath([System.Drawing.SolidBrush]::new($white), $leg)
    $Graphics.DrawPath((New-RoundPen -Color $ink -Width 4), $leg)
    $leg.Dispose()
  }
  foreach ($paw in @(
      @(226, 735, 78, 38),
      @(300, 733, 84, 40),
      @(406, 727, 88, 42)
    )) {
    $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($cream), $paw[0], $paw[1], $paw[2], $paw[3])
    $Graphics.DrawEllipse([System.Drawing.Pen]::new($ink, 4), $paw[0], $paw[1], $paw[2], $paw[3])
  }

  $state = $Graphics.Save()
  $Graphics.TranslateTransform(155, 175)
  $Graphics.ScaleTransform(0.82, 0.82)
  $Graphics.TranslateTransform(-199, -138)
  Draw-Head -Graphics $Graphics -Expression "alert" -Rotation 0
  $Graphics.Restore($state)

  $collarPen = New-RoundPen -Color $amber -Width 8
  $Graphics.DrawLine($collarPen, 245, 393, 351, 396)
  $Graphics.FillEllipse([System.Drawing.SolidBrush]::new($coral), 289, 400, 39, 39)
  $Graphics.DrawEllipse([System.Drawing.Pen]::new($ink, 3), 289, 400, 39, 39)
  $font = [System.Drawing.Font]::new("Segoe UI", 15, [System.Drawing.FontStyle]::Bold)
  $format = [System.Drawing.StringFormat]::new()
  $format.Alignment = [System.Drawing.StringAlignment]::Center
  $format.LineAlignment = [System.Drawing.StringAlignment]::Center
  $Graphics.DrawString(
    "J",
    $font,
    [System.Drawing.Brushes]::White,
    [System.Drawing.RectangleF]::new(286, 399, 45, 42),
    $format
  )
  $font.Dispose()
  $format.Dispose()
  $collarPen.Dispose()

  $bodyGradient.Dispose()
  $bodyPath.Dispose()
  $tailPen.Dispose()
  $tailBrush.Dispose()
  $tailPath.Dispose()
}

function Save-Sprite {
  param([string]$Name, [string]$Expression)
  $canvas = New-Canvas
  $bitmap = $canvas[0]
  $graphics = $canvas[1]
  if ($Name -eq "sleeping") {
    Draw-SleepingCat -Graphics $graphics
  } elseif ($Name -eq "standing") {
    Draw-StandingCat -Graphics $graphics
  } else {
    Draw-SittingCat -Graphics $graphics -Expression $Expression
  }
  $path = Join-Path $spriteDirectory "$Name.png"
  $bitmap.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
  $graphics.Dispose()
  $bitmap.Dispose()
  return $path
}

$states = @(
  @{ Name = "standing"; Label = "全身主形象"; Expression = "alert"; Hint = "参考照片站立姿态，自然头身比与长尾" },
  @{ Name = "idle"; Label = "待机"; Expression = "idle"; Hint = "自然坐姿，轻呼吸与慢眨眼" },
  @{ Name = "thinking"; Label = "思考"; Expression = "thinking"; Hint = "头略偏，视线向上，不夸张歪头" },
  @{ Name = "speaking"; Label = "说话"; Expression = "speaking"; Hint = "小幅张口，保持写实表情" },
  @{ Name = "alert"; Label = "警觉"; Expression = "alert"; Hint = "耳朵抬起，瞳孔略微收窄" },
  @{ Name = "sleeping"; Label = "睡眠"; Expression = "sleeping"; Hint = "参考照片中的蜷卧姿态" }
)

foreach ($state in $states) {
  $state.Path = Save-Sprite -Name $state.Name -Expression $state.Expression
}

$sheet = [System.Drawing.Bitmap]::new(2200, 1200)
$sheetGraphics = [System.Drawing.Graphics]::FromImage($sheet)
$sheetGraphics.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
$sheetGraphics.TextRenderingHint = [System.Drawing.Text.TextRenderingHint]::AntiAliasGridFit
$sheetGraphics.Clear([System.Drawing.ColorTranslator]::FromHtml("#F2EEE8"))

$titleFont = [System.Drawing.Font]::new("Microsoft YaHei UI", 44, [System.Drawing.FontStyle]::Bold)
$subtitleFont = [System.Drawing.Font]::new("Microsoft YaHei UI", 18)
$labelFont = [System.Drawing.Font]::new("Microsoft YaHei UI", 17, [System.Drawing.FontStyle]::Bold)
$smallFont = [System.Drawing.Font]::new("Microsoft YaHei UI", 13)

$sheetGraphics.DrawString("JARVIS CAT / 半写实 2D 原型 02", $titleFont, [System.Drawing.Brushes]::DarkSlateGray, 72, 42)
$sheetGraphics.DrawString(
  "自然头身比 · 杏仁眼 · 细线分级 · 灰白虎斑 · 克制式 Jarvis 科技识别",
  $subtitleFont,
  [System.Drawing.Brushes]::SlateGray,
  76,
  114
)

for ($index = 0; $index -lt $states.Count; $index++) {
  $x = 50 + ($index * 355)
  $card = New-RoundedPath -X $x -Y 185 -Width 325 -Height 600 -Radius 25
  $sheetGraphics.FillPath([System.Drawing.SolidBrush]::new($white), $card)
  $sheetGraphics.DrawPath([System.Drawing.Pen]::new([System.Drawing.Color]::FromArgb(42, $ink), 2), $card)
  $image = [System.Drawing.Image]::FromFile($states[$index].Path)
  $sheetGraphics.DrawImage($image, $x + 18, 198, 289, 350)
  $sheetGraphics.DrawString($states[$index].Label, $labelFont, [System.Drawing.Brushes]::DarkSlateGray, $x + 24, 565)
  $sheetGraphics.DrawString($states[$index].Hint, $smallFont, [System.Drawing.Brushes]::SlateGray, $x + 24, 607)
  $image.Dispose()
  $card.Dispose()
}

$paletteY = 850
$sheetGraphics.DrawString("视觉规范", $labelFont, [System.Drawing.Brushes]::DarkSlateGray, 74, 800)
$palette = @(
  @{ Name = "深墨"; Hex = "#31383A"; Color = $ink },
  @{ Name = "虎斑"; Hex = "#667174"; Color = $furDark },
  @{ Name = "银灰"; Hex = "#929C9F"; Color = $furMid },
  @{ Name = "暖白"; Hex = "#F7F3EB"; Color = $white },
  @{ Name = "猫粉"; Hex = "#D99A9D"; Color = $pink },
  @{ Name = "Jarvis Mint"; Hex = "#9ECDBF"; Color = $mint },
  @{ Name = "琥珀"; Hex = "#C88A43"; Color = $amber }
)
for ($index = 0; $index -lt $palette.Count; $index++) {
  $x = 76 + ($index * 245)
  $brush = [System.Drawing.SolidBrush]::new($palette[$index].Color)
  $sheetGraphics.FillEllipse($brush, $x, $paletteY, 54, 54)
  $sheetGraphics.DrawEllipse([System.Drawing.Pen]::new($ink, 2), $x, $paletteY, 54, 54)
  $sheetGraphics.DrawString($palette[$index].Name, $smallFont, [System.Drawing.Brushes]::DarkSlateGray, $x - 4, $paletteY + 65)
  $sheetGraphics.DrawString($palette[$index].Hex, $smallFont, [System.Drawing.Brushes]::SlateGray, $x - 4, $paletteY + 87)
  $brush.Dispose()
}

$notes = @(
  "比例：头部宽度约为肩宽的 72%，不再使用 1:1 大头比例。",
  "面部：杏仁眼和小瞳孔，避免高饱和卡片眼；口鼻保持真实猫科结构。",
  "线条：细线 + 柔和渐变；仅在轮廓和关键毛色交界处保留深色。",
  "Jarvis 化：薄荷眼光、细琥珀项圈和珊瑚 J 铭牌，不加装甲和夸张光效。",
  "小尺寸：220px 以下隐藏细毛流，只保留额头 M 纹、白胸、环尾和眼睛高光。"
)
$noteY = 1000
foreach ($note in $notes) {
  $sheetGraphics.DrawString($note, $smallFont, [System.Drawing.Brushes]::SlateGray, 78, $noteY)
  $noteY += 35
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
$detailPen.Dispose()

Write-Output "Generated character sheet: $sheetPath"
foreach ($state in $states) {
  Write-Output "Generated sprite: $($state.Path)"
}
