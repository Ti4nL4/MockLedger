import { Sidebar } from "@/components/sidebar";
import { opsNav } from "@/lib/nav";

export default function OpsLayout({ children }: LayoutProps<"/ops">) {
  return (
    <div className="flex flex-1">
      <Sidebar title="Ops" items={opsNav} />
      <main className="flex-1">{children}</main>
    </div>
  );
}
