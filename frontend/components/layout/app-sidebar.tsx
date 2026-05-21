"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Activity,
  AlertTriangle,
  Building2,
  LayoutDashboard,
  Radar,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { OrgSwitcher } from "@/features/organizations/org-switcher";

const navItems = [
  { href: "/dashboard", label: "Dashboard", icon: LayoutDashboard },
  { href: "/monitors", label: "Monitors", icon: Radar },
  { href: "/incidents", label: "Incidents", icon: AlertTriangle },
  { href: "/organizations", label: "Organizations", icon: Building2 },
];

export function AppSidebar() {
  const pathname = usePathname();

  return (
    <aside className="flex h-full w-64 shrink-0 flex-col border-r border-sidebar-border bg-sidebar">
      <div className="flex flex-col gap-1 border-b border-sidebar-border px-4 py-5">
        <Link href="/dashboard" className="flex items-center gap-2 font-semibold tracking-tight">
          <Activity className="size-5 text-primary" />
          Uptor
        </Link>
        <p className="text-xs text-muted-foreground">Uptime operations</p>
      </div>

      <div className="px-3 py-4">
        <OrgSwitcher />
      </div>

      <nav className="flex flex-1 flex-col gap-1 px-3">
        {navItems.map((item) => {
          const active =
            pathname === item.href || pathname.startsWith(`${item.href}/`);
          const Icon = item.icon;
          return (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "flex items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors",
                active
                  ? "bg-sidebar-accent text-sidebar-accent-foreground"
                  : "text-sidebar-foreground hover:bg-sidebar-accent/60 hover:text-sidebar-accent-foreground",
              )}
            >
              <Icon className="size-4" />
              {item.label}
            </Link>
          );
        })}
      </nav>
    </aside>
  );
}
