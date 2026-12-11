import { PagePlaceholder } from "@/components/page-placeholder";

export default function StatementsPage() {
  return (
    <PagePlaceholder
      title="Statements"
      description="Invoices and payouts history for accounting."
      todo={["Filter by type, status, asset, date range", "Export CSV"]}
    />
  );
}
