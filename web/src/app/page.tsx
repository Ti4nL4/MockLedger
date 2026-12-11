import Link from "next/link";

export default function Home() {
  return (
    <main className="mx-auto flex max-w-2xl flex-1 flex-col justify-center gap-6 p-8">
      <h1 className="text-4xl font-semibold">MockLedger</h1>
      <p className="text-lg opacity-70">
        Open-source double-entry ledger &amp; stablecoin settlement sandbox. Create a workspace,
        share payment links, withdraw on-chain and break things on purpose in the Sandbox Lab.
      </p>
      <div className="flex gap-3">
        <Link href="/signup" className="rounded-full bg-foreground px-5 py-2 text-background">
          Get started
        </Link>
        <Link href="/login" className="rounded-full border border-black/15 px-5 py-2 dark:border-white/20">
          Sign in
        </Link>
      </div>
    </main>
  );
}
