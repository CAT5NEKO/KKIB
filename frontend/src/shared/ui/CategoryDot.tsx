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
};

export function CategoryDot({ color }: Props) {
  return (
    <span className={`${styles.dot} ${colorClasses[color] ?? styles.gray}`} aria-hidden="true" />
  );
}
