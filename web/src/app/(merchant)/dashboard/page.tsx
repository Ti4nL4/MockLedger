import { PagePlaceholder } from "@/components/page-placeholder";

export default function DashboardPage() {
  return (
    <PagePlaceholder
      title="Dashboard"
      description="Balances and recent activity for the current workspace."
      todo={[
        "Workspace switcher",
        "Available / Unsettled / Held balances per asset",
        "Recent payments and payouts",
        "Banner when payout_frozen = true",
      ]}
    />
  );
}
