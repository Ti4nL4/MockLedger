import { PagePlaceholder } from "@/components/page-placeholder";

export default function PayoutsPage() {
  return (
    <PagePlaceholder
      title="Payouts"
      description="Withdraw available balance to a verified payout destination."
      todo={[
        "Withdraw modal: pick unlocked destination, amount <= Available, Idempotency-Key per submit",
        "Payout list with status and tx_hash (explorer link) until finalized",
        "Disable withdraw when payout_frozen = true",
      ]}
    />
  );
}
