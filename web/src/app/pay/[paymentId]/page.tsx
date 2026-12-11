import { Suspense } from "react";
import { PagePlaceholder } from "@/components/page-placeholder";

export default function PayPage({ params }: PageProps<"/pay/[paymentId]">) {
  return (
    <main className="mx-auto w-full max-w-lg flex-1">
      <Suspense fallback={<p className="p-8">Loading invoice…</p>}>
        {params.then(({ paymentId }) => (
          <Checkout paymentId={paymentId} />
        ))}
      </Suspense>
    </main>
  );
}

function Checkout({ paymentId }: { paymentId: string }) {
  return (
    <PagePlaceholder
      title="Pay invoice"
      description={`Payment ${paymentId}`}
      todo={[
        "Load GET /api/public/payments/{paymentId}: amount, token, fee, expiry, signed invoice",
        "Connect wallet (MetaMask / Rabby), switch to the invoice chain",
        "Expiry countdown",
        "Approve -> payInvoice(invoice, signature) on MockLedgerGateway",
        "Live status: pending -> confirming -> safe_confirmed -> succeeded",
      ]}
    />
  );
}
