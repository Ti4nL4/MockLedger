import { Sidebar } from "@/components/sidebar";
import { merchantNav } from "@/lib/nav";

export default function MerchantLayout({ children }: LayoutProps<"/">) {
  return (
    <div className="flex flex-1">
      <Sidebar title="Merchant" items={merchantNav} />
      <main className="flex-1">{children}</main>
    </div>
  );
}
