export type NavItem = { href: string; label: string };

export const merchantNav: NavItem[] = [
  { href: "/dashboard", label: "Dashboard" },
  { href: "/payment-links", label: "Payment Links" },
  { href: "/payouts", label: "Payouts" },
  { href: "/statements", label: "Statements" },
  { href: "/ledger", label: "Ledger Explorer" },
  { href: "/settings/destinations", label: "Payout Destinations" },
  { href: "/settings/api-keys", label: "API Keys" },
  { href: "/settings/webhooks", label: "Webhooks" },
  { href: "/sandbox", label: "Sandbox Lab" },
];

export const opsNav: NavItem[] = [
  { href: "/ops", label: "Overview" },
  { href: "/ops/payments", label: "Payments" },
  { href: "/ops/ledger", label: "Ledger" },
  { href: "/ops/discrepancies", label: "Discrepancies & Repair" },
  { href: "/ops/trial-balance", label: "Trial Balance" },
];
