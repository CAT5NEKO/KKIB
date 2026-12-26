import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { IconChevronLeft, IconChevronRight } from "@tabler/icons-react";
import { listEntries } from "../../entities/entry/api";
import type { Entry } from "../../shared/api/types";
import { currentMonth, formatYen, monthRange, shiftMonth } from "../../shared/lib/format";
import styles from "./Pages.module.css";

const weekDays = ["日", "月", "火", "水", "木", "金", "土"];

function monthLabel(month: string) {
  const [yearText, monthText] = month.split("-");
  return `${yearText}年${Number(monthText)}月`;
}

function buildCells(month: string) {
  const [yearText, monthText] = month.split("-");
  const year = Number(yearText);
  const monthIndex = Number(monthText);
  const firstWeekday = new Date(year, monthIndex - 1, 1).getDay();
  const daysInMonth = new Date(year, monthIndex, 0).getDate();
  const cells: Array<string | null> = [];
  for (let i = 0; i < firstWeekday; i += 1) {
    cells.push(null);
  }
  for (let day = 1; day <= daysInMonth; day += 1) {
    cells.push(`${month}-${String(day).padStart(2, "0")}`);
  }
  return cells;
}

export function CalendarPage() {
  const [month, setMonth] = useState(currentMonth);
  const range = monthRange(month);
  const entriesQuery = useQuery({
    queryKey: ["entries", range.from, range.to],
    queryFn: () => listEntries(range.from, range.to),
  });
  const entriesByDate = new Map<string, Entry[]>();
  for (const item of entriesQuery.data ?? []) {
    const list = entriesByDate.get(item.spent_on) ?? [];
    list.push(item);
    entriesByDate.set(item.spent_on, list);
  }
  const cells = buildCells(month);

  return (
    <section className={styles.page}>
      <div className={styles.headerRow}>
        <h1 className={styles.heading}>{monthLabel(month)}</h1>
        <div className={styles.calendarControls}>
          <button
            type="button"
            className={styles.iconButton}
            aria-label="前月"
            onClick={() => setMonth(shiftMonth(month, -1))}
          >
            <IconChevronLeft size={20} aria-hidden="true" />
          </button>
          <button
            type="button"
            className={styles.secondaryButton}
            onClick={() => setMonth(currentMonth())}
          >
            今日
          </button>
          <button
            type="button"
            className={styles.iconButton}
            aria-label="翌月"
            onClick={() => setMonth(shiftMonth(month, 1))}
          >
            <IconChevronRight size={20} aria-hidden="true" />
          </button>
        </div>
      </div>
      <div className={styles.calendarGrid}>
        {weekDays.map((day) => (
          <div key={day} className={styles.weekDay}>
            {day}
          </div>
        ))}
        {cells.map((date, index) => {
          const dayEntries = date ? (entriesByDate.get(date) ?? []) : [];
          const total = dayEntries
            .filter((item) => !item.effective_excluded)
            .reduce((sum, item) => sum + item.amount, 0);
          return (
            <div key={date ?? `empty-${index}`} className={styles.calendarCell}>
              {date ? (
                <>
                  <span className={styles.dayNumber}>{Number(date.slice(-2))}</span>
                  {dayEntries.length > 0 ? (
                    <span className={styles.dayTotal}>{formatYen(total)}</span>
                  ) : null}
                  <ul className={styles.cellEntries}>
                    {dayEntries.slice(0, 2).map((item) => (
                      <li
                        key={item.id}
                        className={item.effective_excluded ? styles.excludedEntry : undefined}
                      >
                        <span>{item.title}</span>
                        <span>{formatYen(item.amount)}</span>
                      </li>
                    ))}
                  </ul>
                  {dayEntries.length > 2 ? (
                    <span className={styles.moreText}>他{dayEntries.length - 2}件</span>
                  ) : null}
                </>
              ) : null}
            </div>
          );
        })}
      </div>
    </section>
  );
}
