import "./jarvis-mark.css";

interface JarvisMarkProps {
  size?: "small" | "medium";
}

export function JarvisMark({ size = "small" }: JarvisMarkProps) {
  return (
    <span aria-hidden="true" className={`jarvis-mark jarvis-mark--${size}`}>
      <span className="jarvis-mark__antenna" />
      <span className="jarvis-mark__eye jarvis-mark__eye--left" />
      <span className="jarvis-mark__eye jarvis-mark__eye--right" />
      <span className="jarvis-mark__mouth" />
    </span>
  );
}
