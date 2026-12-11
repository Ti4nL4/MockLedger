import { PagePlaceholder } from "@/components/page-placeholder";

export default function OpsPaymentsPage() {
  return (
    <PagePlaceholder
      title="Payments"
      description="All pay-ins and payouts across merchants."
      todo={["Search by payment_id, tx_hash, merchant", "Status timeline per payment / payout"]}
    />
  );
}
