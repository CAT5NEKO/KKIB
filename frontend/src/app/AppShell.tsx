import { useEffect } from "react";
import { IconCalendar, IconHome, IconSettings } from "@tabler/icons-react";
import { Link, Outlet, useNavigate } from "@tanstack/react-router";
import { clearDeviceKey } from "../shared/api/deviceKey";
import styles from "./AppShell.module.css";

const navItems = [
  { to: "/", label: "ホーム", icon: IconHome },
  { to: "/calendar", label: "カレンダー", icon: IconCalendar },
  { to: "/settings", label: "設定", icon: IconSettings },
] as const;

export function AppShell() {
  const navigate = useNavigate();

  useEffect(() => {
    function handleUnauthorized() {
      void clearDeviceKey();
      void navigate({ to: "/login" });
    }
    window.addEventListener("kkib:unauthorized", handleUnauthorized);
    return () => window.removeEventListener("kkib:unauthorized", handleUnauthorized);
  }, [navigate]);

  return (
    <div className={styles.shell}>
      <aside className={styles.sidebar}>
        <p className={styles.brand}>家計簿</p>
        <nav aria-label="メインナビゲーション" className={styles.sidebarNav}>
          {navItems.map((item) => (
            <Link
              key={item.to}
              to={item.to}
              className={styles.navLink}
              activeProps={{ className: `${styles.navLink} ${styles.active}` }}
            >
              <item.icon size={20} aria-hidden="true" />
              <span>{item.label}</span>
            </Link>
          ))}
        </nav>
      </aside>
      <main className={styles.main}>
        <Outlet />
      </main>
      <nav aria-label="モバイルナビゲーション" className={styles.bottomNav}>
        {navItems.map((item) => (
          <Link
            key={item.to}
            to={item.to}
            className={styles.bottomLink}
            activeProps={{ className: `${styles.bottomLink} ${styles.active}` }}
          >
            <item.icon size={22} aria-hidden="true" />
            <span>{item.label}</span>
          </Link>
        ))}
      </nav>
    </div>
  );
}
