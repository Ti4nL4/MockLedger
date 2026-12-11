import { PagePlaceholder } from "@/components/page-placeholder";

export default function DestinationsPage() {
  return (
    <PagePlaceholder
      title="Payout Destinations"
      description="Wallets you can withdraw to."
      todo={[
        "Add destination: label, chain, address + sign ownership message from that wallet",
        "Show lock countdown until unlocked_at (24h)",
        "Set default, delete",
      ]}
    />
  );
}
