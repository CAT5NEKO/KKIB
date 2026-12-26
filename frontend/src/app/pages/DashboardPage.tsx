import { useEffect, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { IconChevronLeft, IconChevronRight, IconPlus } from "@tabler/icons-react";
import { apiFetch } from "../../shared/api/client";
import type { DashboardData, TrendData } from "../../shared/api/types";
import { listCategories } from "../../entities/category/api";
import { listRecentEntries } from "../../entities/entry/api";
import { EntryFormContainer } from "../../features/entry-create/container/EntryFormContainer";
import { CategoryDot } from "../../shared/ui/CategoryDot";
import { currentMonth, formatYen, monthRange } from "../../shared/lib/format";
import styles from "./Pages.module.css";

const categoryColorHex: Record<string, string> = {
  red: "#c97a7a",
  orange: "#d3a06f",
  amber: "#cdb26f",
  green: "#86ad86",
  teal: "#74b3ab",
  cyan: "#7fb4c4",
  blue: "#7f9fc4",
  indigo: "#8a8fc4",
  violet: "#a68cc4",
  purple: "#b08cc4",
  pink: "#c98fb3",
  brown: "#ab8d7a",
  gray: "#9ca3af",
};

const donutRadius = 40;
const donutCircumference = 2 * Math.PI * donutRadius;
const recentEntryLimit = 5;

function formatTrendLabel(label: string, granularity: "month" | "year") {
  if (granularity === "month") {
    const parts = label.split("-");
    if (parts.length === 2) {
      return `${Number(parts[1])}月`;
    }
  }
  return `${label}年`;
}

type CategoryTotal = DashboardData["categories"][number];

function buildDonutSegments(items: CategoryTotal[]) {
  const total = items.reduce((sum, item) => sum + Math.max(0, item.total_included), 0);
  let offset = 0;
  const segments = items
    .filter((item) => item.total_included > 0)
    .map((item) => {
      const fraction = total > 0 ? item.total_included / total : 0;
      const segment = {
        ...item,
        dashLength: fraction * donutCircumference,
        dashOffset: -offset * donutCircumference,
      };
      offset += fraction;
      return segment;
    });
  return { total, segments };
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
  const [hoveredTrend, setHoveredTrend] = useState<{
    label: string;
    amount: number;
    index: number;
  } | null>(null);
  const [hoveredCategory, setHoveredCategory] = useState<{ name: string; amount: number } | null>(
    null,
  );
  const trendViewportRef = useRef<HTMLDivElement>(null);
  const [trendViewportWidth, setTrendViewportWidth] = useState(0);
  const [canScrollTrendLeft, setCanScrollTrendLeft] = useState(false);
  const [canScrollTrendRight, setCanScrollTrendRight] = useState(false);
  const range = monthRange(month);
  const dashboardQuery = useQuery({
    queryKey: ["dashboard", month],
    queryFn: () => apiFetch<DashboardData>(`/api/dashboard?month=${month}`),
  });
  const trendQuery = useQuery({
    queryKey: ["trend", granularity],
    queryFn: () => apiFetch<TrendData>(`/api/stats/trend?granularity=${granularity}`),
  });
  const categoriesQuery = useQuery({
    queryKey: ["categories"],
    queryFn: () => listCategories(true),
  });
  const entriesQuery = useQuery({
    queryKey: ["entries", range.from, range.to, "recent"],
    queryFn: () => listRecentEntries(range.from, range.to, recentEntryLimit),
  });
  const isLoading =
    dashboardQuery.isPending ||
    trendQuery.isPending ||
    categoriesQuery.isPending ||
    entriesQuery.isPending;
  const hasError =
    dashboardQuery.isError || trendQuery.isError || categoriesQuery.isError || entriesQuery.isError;
  const dashboard = dashboardQuery.data;
  const trend = trendQuery.data;
  const entries = entriesQuery.data ?? [];
  const allCategories = categoriesQuery.data ?? [];
  const activeCategories = allCategories.filter((item) => item.archived_at === null);
  const categoriesById = new Map(allCategories.map((item) => [item.id, item]));
  const trendPoints = trend?.points ?? [];
  const maxTrend = Math.max(1, ...trendPoints.map((point) => Math.abs(point.total_included)));
  const trendSlotWidth =
    granularity === "month" && trendViewportWidth > 0
      ? Math.min(48, Math.max(20, (trendViewportWidth - 20) / Math.max(1, trendPoints.length)))
      : 48;
  const trendChartWidth =
    granularity === "month" && trendViewportWidth > 0
      ? Math.max(trendViewportWidth, trendPoints.length * trendSlotWidth + 20)
      : Math.max(540, trendPoints.length * trendSlotWidth + 20);
  const categoryTotals = dashboard?.categories ?? [];
  const donut = buildDonutSegments(categoryTotals);
  const categorySum = donut.total;
  const donutSegments = donut.segments;

  useEffect(() => {
    const element = trendViewportRef.current;
    if (!element) {
      return;
    }
    const updateWidth = () => {
      setTrendViewportWidth(element.clientWidth);
    };
    updateWidth();
    const observer = new ResizeObserver(updateWidth);
    observer.observe(element);
    return () => observer.disconnect();
  }, [granularity, trendPoints.length, isLoading]);

  useEffect(() => {
    const element = trendViewportRef.current;
    if (!element) {
      return;
    }
    element.scrollLeft = granularity === "year" ? element.scrollWidth : 0;
    updateTrendScrollState();
  }, [granularity, trendPoints.length, trendViewportWidth, isLoading]);

  function updateTrendScrollState() {
    const element = trendViewportRef.current;
    if (!element) {
      return;
    }
    const maxScroll = element.scrollWidth - element.clientWidth;
    setCanScrollTrendLeft(element.scrollLeft > 1);
    setCanScrollTrendRight(element.scrollLeft < maxScroll - 1);
  }

  function scrollTrend(direction: number) {
    const element = trendViewportRef.current;
    if (!element) {
      return;
    }
    element.scrollBy({
      left: direction * Math.max(220, element.clientWidth * 0.8),
      behavior: "smooth",
    });
  }

  return (
    <section className={styles.page}>
      <div className={styles.headerRow}>
        <p className={styles.date}>{today}</p>
        <button type="button" className={styles.primaryButton} onClick={() => setFormOpen(true)}>
          <IconPlus size={18} aria-hidden="true" />
          新規追加
        </button>
      </div>
      {isLoading ? (
        <div className={styles.panel} aria-busy="true">
          <span className={styles.srOnly}>読み込み中</span>
          <div className={styles.skeletonLine} />
          <div className={styles.skeletonBlock} />
          <div className={styles.skeletonLine} />
        </div>
      ) : hasError ? (
        <div className={styles.panel} role="alert">
          <p className={styles.error}>データの読み込みに失敗しました。リロードしてください。</p>
        </div>
      ) : (
        <>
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
              <p className={styles.amountSmall}>
                {formatYen(dashboard?.today.total_included ?? 0)}
              </p>
            </div>
            <div className={styles.panel}>
              <h2 className={styles.subheading}>今週</h2>
              <p className={styles.amountSmall}>{formatYen(dashboard?.week.total_included ?? 0)}</p>
            </div>
          </div>
          <div className={styles.chartsRow}>
            <div className={styles.panel}>
              <div className={styles.headerRow}>
                <h2 className={styles.heading}>推移</h2>
                <div className={styles.trendControls}>
                  {granularity === "year" ? (
                    <div className={styles.scrollButtons}>
                      <button
                        type="button"
                        className={styles.iconButton}
                        aria-label="前へスクロール"
                        disabled={!canScrollTrendLeft}
                        onClick={() => scrollTrend(-1)}
                      >
                        <IconChevronLeft size={18} aria-hidden="true" />
                      </button>
                      <button
                        type="button"
                        className={styles.iconButton}
                        aria-label="次へスクロール"
                        disabled={!canScrollTrendRight}
                        onClick={() => scrollTrend(1)}
                      >
                        <IconChevronRight size={18} aria-hidden="true" />
                      </button>
                    </div>
                  ) : null}
                  <div className={styles.segmented} role="group" aria-label="推移の切替">
                    <button
                      type="button"
                      className={granularity === "month" ? styles.segmentActive : styles.segment}
                      onClick={() => {
                        setHoveredTrend(null);
                        setGranularity("month");
                      }}
                    >
                      月次
                    </button>
                    <button
                      type="button"
                      className={granularity === "year" ? styles.segmentActive : styles.segment}
                      onClick={() => {
                        setHoveredTrend(null);
                        setGranularity("year");
                      }}
                    >
                      年次
                    </button>
                  </div>
                </div>
              </div>
              <p className={styles.srOnly} aria-live="polite">
                {hoveredTrend ? `${hoveredTrend.label}: ${formatYen(hoveredTrend.amount)}` : ""}
              </p>
              {trendPoints.length > 0 ? (
                <div
                  className={styles.trendViewport}
                  ref={trendViewportRef}
                  onScroll={updateTrendScrollState}
                >
                  <svg
                    width={trendChartWidth}
                    height={180}
                    viewBox={`0 0 ${trendChartWidth} 180`}
                    role="img"
                    aria-label="支出推移の棒グラフ"
                    className={styles.chart}
                  >
                    {trendPoints.map((point, index) => {
                      const height = (Math.abs(point.total_included) / maxTrend) * 112;
                      const barHeight = Math.max(height, 2);
                      const slotStart = 10 + index * trendSlotWidth;
                      const barWidth = trendSlotWidth * 0.62;
                      const x = slotStart + (trendSlotWidth - barWidth) / 2;
                      const active = hoveredTrend?.label === point.label;
                      return (
                        <g key={point.label}>
                          <rect
                            x={x}
                            y={142 - barHeight}
                            width={barWidth}
                            height={barHeight}
                            rx={2}
                            fill={active ? "var(--color-accent-strong)" : "var(--color-accent)"}
                            onMouseEnter={() =>
                              setHoveredTrend({
                                label: formatTrendLabel(point.label, granularity),
                                amount: point.total_included,
                                index,
                              })
                            }
                            onMouseLeave={() => setHoveredTrend(null)}
                          />
                          <title>
                            {formatTrendLabel(point.label, granularity)}:{" "}
                            {formatYen(point.total_included)}
                          </title>
                          <text
                            x={slotStart + trendSlotWidth / 2}
                            y={164}
                            textAnchor="middle"
                            fontSize="10"
                          >
                            {formatTrendLabel(point.label, granularity)}
                          </text>
                        </g>
                      );
                    })}
                    <g pointerEvents="none">
                      {hoveredTrend
                        ? (() => {
                            const point = trendPoints[hoveredTrend.index];
                            if (!point) {
                              return null;
                            }
                            const barHeight = Math.max(
                              (Math.abs(point.total_included) / maxTrend) * 112,
                              2,
                            );
                            const tooltipText = `${hoveredTrend.label}: ${formatYen(hoveredTrend.amount)}`;
                            const boxWidth = Math.max(96, tooltipText.length * 9 + 20);
                            const rawCenter =
                              10 + hoveredTrend.index * trendSlotWidth + trendSlotWidth / 2;
                            const center = Math.min(
                              Math.max(rawCenter, boxWidth / 2 + 4),
                              trendChartWidth - boxWidth / 2 - 4,
                            );
                            const top = Math.max(4, 142 - barHeight - 30);
                            return (
                              <>
                                <rect
                                  x={center - boxWidth / 2}
                                  y={top}
                                  width={boxWidth}
                                  height={22}
                                  rx={4}
                                  fill="#111827"
                                />
                                <text
                                  x={center}
                                  y={top + 15}
                                  textAnchor="middle"
                                  fontSize="10"
                                  fill="#ffffff"
                                >
                                  {tooltipText}
                                </text>
                              </>
                            );
                          })()
                        : null}
                    </g>
                  </svg>
                </div>
              ) : (
                <p className={styles.placeholder}>まだ記録がありません</p>
              )}
            </div>
            <div className={styles.panel}>
              <h2 className={styles.heading}>カテゴリ別内訳</h2>
              <p className={styles.chartReadout} aria-live="polite">
                {hoveredCategory
                  ? `${hoveredCategory.name}: ${formatYen(hoveredCategory.amount)}`
                  : `集計対象外: ${formatYen(dashboard?.total_excluded ?? 0)}`}
              </p>
              {categoryTotals.length > 0 && categorySum > 0 ? (
                <div className={styles.categoryContent}>
                  <svg
                    viewBox="0 0 120 120"
                    role="img"
                    aria-label="カテゴリ別の円グラフ"
                    className={styles.donut}
                  >
                    {donutSegments.map((segment) => {
                      const active = hoveredCategory?.name === segment.name;
                      return (
                        <circle
                          key={segment.category_id}
                          cx="60"
                          cy="60"
                          r={donutRadius}
                          fill="none"
                          stroke={categoryColorHex[segment.color] ?? "#9ca3af"}
                          strokeWidth={active ? 22 : 18}
                          strokeDasharray={`${segment.dashLength} ${donutCircumference}`}
                          strokeDashoffset={segment.dashOffset}
                          transform="rotate(-90 60 60)"
                          onMouseEnter={() =>
                            setHoveredCategory({
                              name: segment.name,
                              amount: segment.total_included,
                            })
                          }
                          onMouseLeave={() => setHoveredCategory(null)}
                        />
                      );
                    })}
                  </svg>
                  <ul className={styles.legendList}>
                    {categoryTotals.map((item) => (
                      <li
                        key={item.category_id}
                        className={
                          hoveredCategory?.name === item.name
                            ? styles.legendRowActive
                            : styles.legendRow
                        }
                        onMouseEnter={() =>
                          setHoveredCategory({ name: item.name, amount: item.total_included })
                        }
                        onMouseLeave={() => setHoveredCategory(null)}
                      >
                        <span className={styles.legendName}>
                          <CategoryDot color={item.color} />
                          {item.name}
                        </span>
                        <span>{formatYen(item.total_included)}</span>
                      </li>
                    ))}
                  </ul>
                </div>
              ) : (
                <p className={styles.placeholder}>まだ記録がありません</p>
              )}
            </div>
          </div>
          <div className={styles.panel}>
            <h2 className={styles.heading}>最近の記録</h2>
            {entries.length > 0 ? (
              <ul className={styles.recentList}>
                {entries.slice(0, recentEntryLimit).map((item) => {
                  const category = categoriesById.get(item.category_id);
                  return (
                    <li key={item.id} className={styles.recentRow}>
                      <span className={styles.recentDate}>
                        {item.spent_on.slice(5).replace("-", "/")}
                      </span>
                      <span className={styles.recentBody}>
                        <span className={styles.recentTitle}>{item.title}</span>
                        {category ? (
                          <span className={styles.recentMeta}>
                            <CategoryDot color={category.color} />
                            {category.name}
                          </span>
                        ) : null}
                      </span>
                      <span className={styles.recentAmount}>{formatYen(item.amount)}</span>
                      <span className={styles.recentBadgeSlot}>
                        {item.effective_excluded ? (
                          <span className={styles.badge}>除外</span>
                        ) : null}
                      </span>
                    </li>
                  );
                })}
              </ul>
            ) : (
              <p className={styles.placeholder}>まだ記録がありません</p>
            )}
          </div>
          {formOpen && activeCategories.length > 0 ? (
            <EntryFormContainer categories={activeCategories} onClose={() => setFormOpen(false)} />
          ) : null}
        </>
      )}
    </section>
  );
}
