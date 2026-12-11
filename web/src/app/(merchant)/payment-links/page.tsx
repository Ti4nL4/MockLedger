import { PagePlaceholder } from "@/components/page-placeholder";

export default function PaymentLinksPage() {
  return (
    <PagePlaceholder
      title="Payment Links"
      description="Create shareable /pay/{payment_id} links."
      todo={[
        "Form: amount, token (allowlisted assets), expiry",
        "Show fee preview: fee = floor(amount * feeBps / 10000)",
        "Copy public link, list existing links with status",
      ]}
    />
  );
}
