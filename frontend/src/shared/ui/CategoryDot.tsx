import styles from "./CategoryDot.module.css";

const colorClasses: Record<string, string | undefined> = {
  red: styles.red,
  orange: styles.orange,
  amber: styles.amber,
  green: styles.green,
  teal: styles.teal,
  cyan: styles.cyan,
  blue: styles.blue,
  indigo: styles.indigo,
  violet: styles.violet,
  purple: styles.purple,
  pink: styles.pink,
  brown: styles.brown,
  gray: styles.gray,
};

type Props = {
  color: string;
  size?: "sm" | "md";
};

export function CategoryDot({ color, size = "sm" }: Props) {
  const colorClass = colorClasses[color] ?? styles.gray ?? "";
  const sizeClass = size === "md" ? (styles.md ?? "") : "";
  return <span className={`${styles.dot} ${sizeClass} ${colorClass}`} aria-hidden="true" />;
}
