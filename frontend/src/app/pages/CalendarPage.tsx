import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { IconChevronLeft, IconChevronRight } from "@tabler/icons-react";
import { listCategories } from "../../entities/category/api";
import { listEntries } from "../../entities/entry/api";
import type { Category, Entry } from "../../shared/api/types";
import { EntryFormContainer } from "../../features/entry-create/container/EntryFormContainer";
import { CategoryDot } from "../../shared/ui/CategoryDot";
import { currentMonth, formatYen, monthRange, shiftMonth } from "../../shared/lib/format";
import styles from "./Pages.module.css";

const weekDays = ["日", "月", "火", "水", "木", "金", "土"];
const minCalendarYear = 1970;
const maxFutureYears = 5;
const monthsPerYear = 12;
const monthNumbers = Array.from({ length: monthsPerYear }, (_, index) => index + 1);

function todayIso(): string {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}-${String(
    now.getDate(),
  ).padStart(2, "0")}`;
}

function getInitialSelection() {
  return { month: currentMonth(), date: todayIso() };
}

function monthLabel(month: string) {
  const [yearText, monthText] = month.split("-");
  return `${yearText}年${Number(monthText)}月`;
}

function dayLabel(date: string) {
  const [, monthText, dayText] = date.split("-");
  return `${Number(monthText)}月${Number(dayText)}日`;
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
  const [initial] = useState(getInitialSelection);
  const [month, setMonth] = useState(initial.month);
  const currentYear = Number(initial.month.split("-")[0]);
  const [selectedDate, setSelectedDate] = useState(initial.date);
  const [formOpen, setFormOpen] = useState(false);
  const [editingEntry, setEditingEntry] = useState<Entry | null>(null);
  const range = monthRange(month);
  const entriesQuery = useQuery({
    queryKey: ["entries", range.from, range.to, "all"],
    queryFn: () => listEntries(range.from, range.to),
  });
  const categoriesQuery = useQuery({
    queryKey: ["categories"],
    queryFn: () => listCategories(true),
  });
  const isLoading = entriesQuery.isPending || categoriesQuery.isPending;
  const hasError = entriesQuery.isError || categoriesQuery.isError;
  const entriesByDate = new Map<string, Entry[]>();
  for (const item of entriesQuery.data ?? []) {
    const list = entriesByDate.get(item.spent_on) ?? [];
    list.push(item);
    entriesByDate.set(item.spent_on, list);
  }
  const allCategories = categoriesQuery.data ?? [];
  const categoriesById = new Map(allCategories.map((item) => [item.id, item]));
  const activeCategories = allCategories.filter(
    (item): item is Category => item.archived_at === null,
  );
  const cells = buildCells(month);
  const selectedEntries = entriesByDate.get(selectedDate) ?? [];
  const selectedTotal = selectedEntries
    .filter((item) => !item.effective_excluded)
    .reduce((sum, item) => sum + item.amount, 0);

  function selectMonth(nextMonth: string) {
    setMonth(nextMonth);
    if (nextMonth === currentMonth()) {
      setSelectedDate(todayIso());
    } else {
      setSelectedDate(`${nextMonth}-01`);
    }
  }

  function moveMonth(delta: number) {
    selectMonth(shiftMonth(month, delta));
  }

  function goToday() {
    const selection = getInitialSelection();
    setMonth(selection.month);
    setSelectedDate(selection.date);
  }

  const selectedYear = Number(month.split("-")[0]);
  const selectedMonth = Number(month.split("-")[1]);
  const startYear = Math.min(minCalendarYear, selectedYear);
  const endYear = Math.max(currentYear + maxFutureYears, selectedYear);
  const yearOptions: number[] = [];
  for (let value = startYear; value <= endYear; value += 1) {
    yearOptions.push(value);
  }

  function changeYear(nextYear: number) {
    selectMonth(`${nextYear}-${String(selectedMonth).padStart(2, "0")}`);
  }

  function changeMonthNumber(nextMonthNumber: number) {
    selectMonth(`${selectedYear}-${String(nextMonthNumber).padStart(2, "0")}`);
  }

  return (
    <section className={styles.page}>
      <div className={styles.headerRow}>
        <h1 className={styles.heading}>{monthLabel(month)}</h1>
        <div className={styles.calendarControls}>
          <button
            type="button"
            className={styles.iconButton}
            aria-label="前月"
            onClick={() => moveMonth(-1)}
          >
            <IconChevronLeft size={20} aria-hidden="true" />
          </button>
          <select
            className={styles.calendarSelect}
            aria-label="表示年"
            value={selectedYear}
            onChange={(event) => changeYear(Number(event.target.value))}
          >
            {yearOptions.map((year) => (
              <option key={year} value={year}>
                {year}年
              </option>
            ))}
          </select>
          <select
            className={styles.calendarSelect}
            aria-label="表示月"
            value={selectedMonth}
            onChange={(event) => changeMonthNumber(Number(event.target.value))}
          >
            {monthNumbers.map((monthNumber) => (
              <option key={monthNumber} value={monthNumber}>
                {monthNumber}月
              </option>
            ))}
          </select>
          <button type="button" className={styles.secondaryButton} onClick={goToday}>
            今日
          </button>
          <button
            type="button"
            className={styles.iconButton}
            aria-label="翌月"
            onClick={() => moveMonth(1)}
          >
            <IconChevronRight size={20} aria-hidden="true" />
          </button>
        </div>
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
          <p className={styles.error}>カレンダーの読み込みに失敗しました。</p>
        </div>
      ) : (
        <>
          <div className={styles.calendarGrid}>
            {weekDays.map((day) => (
              <div key={day} className={styles.weekDay}>
                {day}
              </div>
            ))}
            {cells.map((date, index) => {
              if (!date) {
                return <div key={`empty-${index}`} className={styles.calendarCellEmpty} />;
              }
              const dayEntries = entriesByDate.get(date) ?? [];
              const total = dayEntries
                .filter((item) => !item.effective_excluded)
                .reduce((sum, item) => sum + item.amount, 0);
              const selected = date === selectedDate;
              return (
                <button
                  key={date}
                  type="button"
                  aria-label={dayLabel(date)}
                  aria-pressed={selected}
                  className={selected ? styles.calendarCellSelected : styles.calendarCell}
                  onClick={() => setSelectedDate(date)}
                >
                  <span className={styles.dayNumber}>{Number(date.slice(-2))}</span>
                  {dayEntries.length > 0 ? (
                    <span className={styles.dayTotal}>{formatYen(total)}</span>
                  ) : null}
                  {dayEntries.length > 0 ? (
                    <span className={styles.cellEntries}>
                      {dayEntries.slice(0, 2).map((item) => (
                        <span
                          key={item.id}
                          className={item.effective_excluded ? styles.excludedEntry : undefined}
                        >
                          <span>{item.title}</span>
                          <span>{formatYen(item.amount)}</span>
                        </span>
                      ))}
                      {dayEntries.length > 2 ? (
                        <span className={styles.moreText}>他{dayEntries.length - 2}件</span>
                      ) : null}
                    </span>
                  ) : null}
                </button>
              );
            })}
          </div>
          <div className={styles.dayPanel}>
            <div className={styles.headerRow}>
              <h2 className={styles.subheading}>
                {dayLabel(selectedDate)}の記録
                {selectedEntries.length > 0 ? `（${formatYen(selectedTotal)}）` : ""}
              </h2>
              {activeCategories.length > 0 ? (
                <button
                  type="button"
                  className={styles.primaryButton}
                  onClick={() => {
                    setEditingEntry(null);
                    setFormOpen(true);
                  }}
                >
                  この日に追加
                </button>
              ) : null}
            </div>
            {selectedEntries.length === 0 ? (
              <p className={styles.placeholder}>この日の記録はありません</p>
            ) : (
              <ul className={styles.dayEntryList}>
                {selectedEntries.map((item) => {
                  const category = categoriesById.get(item.category_id);
                  return (
                    <li key={item.id} className={styles.dayEntryRow}>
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
                      <button
                        type="button"
                        className={`${styles.secondaryButton} ${styles.rowActionButton}`}
                        onClick={() => {
                          setEditingEntry(item);
                          setFormOpen(true);
                        }}
                      >
                        編集
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
          {formOpen && (editingEntry || activeCategories.length > 0) ? (
            <EntryFormContainer
              categories={editingEntry ? allCategories : activeCategories}
              initialDate={selectedDate}
              entryToEdit={editingEntry ?? undefined}
              onClose={() => {
                setFormOpen(false);
                setEditingEntry(null);
              }}
            />
          ) : null}
        </>
      )}
    </section>
  );
}
