import idleCat from "../pet/assets/jarvis-cat-idle.png";
import "./cat-avatar.css";

interface CatAvatarProps {
  size?: "small" | "medium";
}

export function CatAvatar({ size = "small" }: CatAvatarProps) {
  return (
    <span aria-hidden="true" className={`cat-avatar cat-avatar--${size}`}>
      <img alt="" decoding="async" draggable={false} src={idleCat} />
    </span>
  );
}
