param(
  [string]$OutputPath = (Join-Path $PSScriptRoot "appicon.png")
)

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing

function New-RoundedRectanglePath {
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

$bitmap = [System.Drawing.Bitmap]::new(1024, 1024, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
$graphics = [System.Drawing.Graphics]::FromImage($bitmap)
$graphics.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
$graphics.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
$graphics.CompositingQuality = [System.Drawing.Drawing2D.CompositingQuality]::HighQuality
$graphics.Clear([System.Drawing.Color]::Transparent)

$ink = [System.Drawing.ColorTranslator]::FromHtml("#263733")
$mint = [System.Drawing.ColorTranslator]::FromHtml("#BFF3DC")
$coral = [System.Drawing.ColorTranslator]::FromHtml("#EF7C59")
$face = [System.Drawing.ColorTranslator]::FromHtml("#243632")
$shellLight = [System.Drawing.ColorTranslator]::FromHtml("#FFF1BD")
$shellDark = [System.Drawing.ColorTranslator]::FromHtml("#DE913B")

$shadowBrush = [System.Drawing.SolidBrush]::new(
  [System.Drawing.Color]::FromArgb(42, $ink)
)
$graphics.FillEllipse($shadowBrush, 205, 832, 614, 90)

$antennaPen = [System.Drawing.Pen]::new($ink, 38)
$antennaPen.StartCap = [System.Drawing.Drawing2D.LineCap]::Round
$antennaPen.EndCap = [System.Drawing.Drawing2D.LineCap]::Round
$graphics.DrawLine($antennaPen, 512, 280, 512, 158)
$graphics.FillEllipse([System.Drawing.SolidBrush]::new($coral), 445, 62, 134, 134)
$graphics.DrawEllipse([System.Drawing.Pen]::new($ink, 30), 445, 62, 134, 134)

$armBrush = [System.Drawing.Drawing2D.LinearGradientBrush]::new(
  [System.Drawing.RectangleF]::new(110, 470, 804, 310),
  $shellLight,
  $shellDark,
  55.0
)
$armOutline = [System.Drawing.Pen]::new($ink, 34)
$graphics.FillEllipse($armBrush, 105, 470, 175, 285)
$graphics.DrawEllipse($armOutline, 105, 470, 175, 285)
$graphics.FillEllipse($armBrush, 744, 470, 175, 285)
$graphics.DrawEllipse($armOutline, 744, 470, 175, 285)

$headPath = New-RoundedRectanglePath -X 172 -Y 228 -Width 680 -Height 630 -Radius 220
$headBrush = [System.Drawing.Drawing2D.LinearGradientBrush]::new(
  [System.Drawing.RectangleF]::new(172, 228, 680, 630),
  $shellLight,
  $shellDark,
  58.0
)
$headOutline = [System.Drawing.Pen]::new($ink, 38)
$headOutline.LineJoin = [System.Drawing.Drawing2D.LineJoin]::Round
$graphics.FillPath($headBrush, $headPath)
$graphics.DrawPath($headOutline, $headPath)

$highlightBrush = [System.Drawing.SolidBrush]::new(
  [System.Drawing.Color]::FromArgb(112, [System.Drawing.Color]::White)
)
$graphics.FillEllipse($highlightBrush, 305, 325, 92, 62)

$facePath = New-RoundedRectanglePath -X 280 -Y 420 -Width 464 -Height 292 -Radius 122
$faceBrush = [System.Drawing.SolidBrush]::new($face)
$faceOutline = [System.Drawing.Pen]::new($ink, 22)
$faceOutline.LineJoin = [System.Drawing.Drawing2D.LineJoin]::Round
$graphics.FillPath($faceBrush, $facePath)
$graphics.DrawPath($faceOutline, $facePath)

$eyeGlow = [System.Drawing.SolidBrush]::new(
  [System.Drawing.Color]::FromArgb(40, $mint)
)
$eyeBrush = [System.Drawing.SolidBrush]::new($mint)
foreach ($eyeX in @(418, 564)) {
  $graphics.FillEllipse($eyeGlow, $eyeX - 16, 515, 74, 106)
  $graphics.FillEllipse($eyeBrush, $eyeX, 530, 42, 76)
}

$cheekBrush = [System.Drawing.SolidBrush]::new(
  [System.Drawing.Color]::FromArgb(150, $coral)
)
$graphics.FillEllipse($cheekBrush, 350, 635, 72, 28)
$graphics.FillEllipse($cheekBrush, 602, 635, 72, 28)

$smilePen = [System.Drawing.Pen]::new($mint, 18)
$smilePen.StartCap = [System.Drawing.Drawing2D.LineCap]::Round
$smilePen.EndCap = [System.Drawing.Drawing2D.LineCap]::Round
$graphics.DrawArc($smilePen, 455, 580, 114, 64, 18, 144)

$bitmap.Save($OutputPath, [System.Drawing.Imaging.ImageFormat]::Png)

$smilePen.Dispose()
$cheekBrush.Dispose()
$eyeBrush.Dispose()
$eyeGlow.Dispose()
$faceOutline.Dispose()
$faceBrush.Dispose()
$facePath.Dispose()
$highlightBrush.Dispose()
$headOutline.Dispose()
$headBrush.Dispose()
$headPath.Dispose()
$armOutline.Dispose()
$armBrush.Dispose()
$antennaPen.Dispose()
$shadowBrush.Dispose()
$graphics.Dispose()
$bitmap.Dispose()

Write-Output "Generated $OutputPath"
