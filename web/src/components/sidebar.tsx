import Link from "next/link";
import type { NavItem } from "@/lib/nav";

export function Sidebar({ title, items }: { title: string; items: NavItem[] }) {
  return (
    <aside className="w-60 shrink-0 border-r border-black/10 p-4 dark:border-white/10">
      <Link href="/" className="mb-6 block text-lg font-semibold">
        MockLedger <span className="text-sm font-normal opacity-60">{title}</span>
      </Link>
      <nav className="flex flex-col gap-1 text-sm">
        {items.map((item) => (
          <Link
            key={item.href}
            href={item.href}
            className="rounded px-2 py-1.5 hover:bg-black/5 dark:hover:bg-white/10"
          >
            {item.label}
          </Link>
        ))}
      </nav>
    </aside>
  );
}
