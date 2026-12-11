import { PagePlaceholder } from "@/components/page-placeholder";

export default function SignupPage() {
  return (
    <PagePlaceholder
      title="Create account"
      description="Sign up, then create your first merchant workspace."
      todo={[
        "Email + password sign-up -> POST /api/auth/signup",
        "Or sign up with wallet via SIWE",
        "Onboarding step: create workspace (business name) -> POST /api/portal/workspaces",
      ]}
    />
  );
}
