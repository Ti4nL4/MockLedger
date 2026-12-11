import { PagePlaceholder } from "@/components/page-placeholder";

export default function LoginPage() {
  return (
    <PagePlaceholder
      title="Sign in"
      description="Email + password or Sign-In with Ethereum."
      todo={[
        "Email + password form -> POST /api/auth/login (HttpOnly session cookie)",
        "Sign-In with Ethereum: GET /api/auth/siwe/nonce, sign EIP-4361 message, POST /api/auth/siwe/verify",
        "Redirect merchants to /dashboard, ops users to /ops",
      ]}
    />
  );
}
