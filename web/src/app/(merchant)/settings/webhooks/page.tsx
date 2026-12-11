import { PagePlaceholder } from "@/components/page-placeholder";

export default function WebhooksPage() {
  return (
    <PagePlaceholder
      title="Webhooks"
      description="Receive HMAC-SHA256 signed events."
      todo={[
        "Endpoint URL, enable / disable",
        "Reveal / rotate signing secret",
        "Delivery history (from outbox_events) with manual retry",
      ]}
    />
  );
}
