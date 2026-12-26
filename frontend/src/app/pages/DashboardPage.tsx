import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { IconPlus } from "@tabler/icons-react";
import { apiFetch } from "../../shared/api/client";
import type { DashboardData, TrendData } from "../../shared/api/types";
import { listCategories } from "../../entities/category/api";
import { listEntries } from "../../entities/entry/api";
import { EntryFormContainer } from "../../features/entry-create/container/EntryFormContainer";
import { currentMonth, formatYen, monthRange } from "../../shared/lib/format";
import styles from "./Pages.module.css";

function formatTrendLabel(label: string, granularity: "month" | "year") {
  if (granularity === "month") {
    const parts = label.split("-");
    if (parts.length === 2) {
      return `${Number(parts[1])}月`;
    }
  }
  return `${label}年`;
}

function getTodayLabel() {
  return new Intl.DateTimeFormat("ja-JP", {
    year: "numeric",
    month: "long",
    day: "numeric",
    weekday: "short",
  }).format(new Date());
}

export function DashboardPage() {
  const [today] = useState(getTodayLabel);
  const [month] = useState(currentMonth);
  const [granularity, setGranularity] = useState<"month" | "year">("month");
  const [formOpen, setFormOpen] = useState(false);
  const range = monthRange(month);
  const dashboardQuery = useQuery({
    queryKey: ["dashboard", month],
    queryFn: () => apiFetch<DashboardData>(`/api/dashboard?month=${month}`),
  });
  const trendQuery = useQuery({
    queryKey: ["trend", granularity],
    queryFn: () => apiFetch<TrendData>(`/api/stats/trend?granularity=${granularity}`),
  });
  const categoriesQuery = useQuery({ queryKey: ["categories"], queryFn: () => listCategories() });
  const entriesQuery = useQuery({
    queryKey: ["entries", range.from, range.to],
    queryFn: () => listEntries(range.from, range.to),
  });
  const dashboard = dashboardQuery.data;
  const trend = trendQuery.data;
  const entries = entriesQuery.data ?? [];
  const activeCategories = (categoriesQuery.data ?? []).filter((item) => item.archived_at === null);
  const maxTrend = Math.max(
    1,
    ...(trend?.points.map((point) => Math.abs(point.total_included)) ?? [1]),
  );
  const maxCategory = Math.max(
    1,
    ...(dashboard?.categories.map((item) => Math.abs(item.total_included)) ?? [1]),
  );

  return (
    <section className={styles.page}>
      <div className={styles.headerRow}>
        <p className={styles.date}>{today}</p>
        <button type="button" className={styles.primaryButton} onClick={() => setFormOpen(true)}>
          <IconPlus size={18} aria-hidden="true" />
          新規追加
        </button>
      </div>
      <div className={styles.panel}>
        <h1 className={styles.heading}>今月の実質支出</h1>
        <p className={styles.amount}>{formatYen(dashboard?.total_included ?? 0)}</p>
        {dashboard ? (
          <p className={styles.muted}>
            先月比 {formatYen(dashboard.previous_month.diff ?? 0)}
            {dashboard.previous_month.ratio !== null
              ? ` (${(dashboard.previous_month.ratio * 100).toFixed(1)}%)`
              : ""}
          </p>
        ) : null}
        <p className={styles.muted}>集計対象外: {formatYen(dashboard?.total_excluded ?? 0)}</p>
      </div>
      <div className={styles.twoColumns}>
        <div className={styles.panel}>
          <h2 className={styles.subheading}>今日</h2>
          <p className={styles.amountSmall}>{formatYen(dashboard?.today.total_included ?? 0)}</p>
        </div>
        <div className={styles.panel}>
          <h2 className={styles.subheading}>今週</h2>
          <p className={styles.amountSmall}>{formatYen(dashboard?.week.total_included ?? 0)}</p>
        </div>
      </div>
      <div className={styles.panel}>
        <div className={styles.headerRow}>
          <h2 className={styles.heading}>推移</h2>
          <div className={styles.segmented} role="group" aria-label="推移の切替">
            <button
              type="button"
              className={granularity === "month" ? styles.segmentActive : styles.segment}
              onClick={() => setGranularity("month")}
            >
              月次
            </button>
            <button
              type="button"
              className={granularity === "year" ? styles.segmentActive : styles.segment}
              onClick={() => setGranularity("year")}
            >
              年次
            </button>
          </div>
        </div>
        {trend && trend.points.length > 0 ? (
          <svg
            viewBox="0 0 320 120"
            role="img"
            aria-label="支出推移の棒グラフ"
            className={styles.chart}
          >
            {trend.points.map((point, index) => {
              const width = 300 / trend.points.length;
              const height = (Math.abs(point.total_included) / maxTrend) * 90;
              return (
                <g key={point.label}>
                  <rect
                    x={10 + index * width + width * 0.15}
                    y={100 - height}
                    width={width * 0.7}
                    height={height}
                    fill="var(--color-accent)"
                  />
                  <title>
                    {point.label}: {formatYen(point.total_included)}
                  </title>
                  <text x={10 + index * width + width / 2} y={115} textAnchor="middle" fontSize="6">
                    {formatTrendLabel(point.label, granularity)}
                  </text>
                </g>
              );
            })}
          </svg>
        ) : (
          <p className={styles.placeholder}>まだ記録がありません</p>
        )}
      </div>
      <div className={styles.panel}>
        <h2 className={styles.heading}>カテゴリ別内訳</h2>
        {dashboard && dashboard.categories.length > 0 ? (
          <ul className={styles.list}>
            {dashboard.categories.map((item) => (
              <li key={item.category_id} className={styles.listRow}>
                <span>{item.name}</span>
                <progress
                  max={maxCategory}
                  value={Math.abs(item.total_included)}
                  aria-label={`${item.name}の内訳`}
                />
                <span>{formatYen(item.total_included)}</span>
              </li>
            ))}
          </ul>
        ) : (
          <p className={styles.placeholder}>まだ記録がありません</p>
        )}
      </div>
      <div className={styles.panel}>
        <h2 className={styles.heading}>最近の記録</h2>
        {entries.length > 0 ? (
          <ul className={styles.list}>
            {entries.slice(0, 5).map((item) => (
              <li key={item.id} className={styles.listRow}>
                <span>{item.spent_on}</span>
                <span>{item.title}</span>
                <span>{formatYen(item.amount)}</span>
                {item.effective_excluded ? <span className={styles.badge}>除外</span> : null}
              </li>
            ))}
          </ul>
        ) : (
          <p className={styles.placeholder}>まだ記録がありません</p>
        )}
      </div>
      {formOpen && activeCategories.length > 0 ? (
        <EntryFormContainer categories={activeCategories} onClose={() => setFormOpen(false)} />
      ) : null}
    </section>
  );
}
