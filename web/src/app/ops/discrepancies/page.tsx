import { PagePlaceholder } from "@/components/page-placeholder";

export default function OpsDiscrepanciesPage() {
  return (
    <PagePlaceholder
      title="Discrepancies & Repair"
      description="Dual-control: one operator proposes, a different approver decides."
      todo={[
        "Discrepancy list (severity, source, amount, block F)",
        "ops_operator: create proposal with reason_code, evidence_ref, journal lines",
        "ops_approver: approve / reject (self-approval blocked)",
        "Audit trail per proposal",
      ]}
    />
  );
}
