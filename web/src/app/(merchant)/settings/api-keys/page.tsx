import { PagePlaceholder } from "@/components/page-placeholder";

export default function ApiKeysPage() {
  return (
    <PagePlaceholder
      title="API Keys"
      description="Keys for the server-to-server /v1 API."
      todo={[
        "Create key with name; show plaintext exactly once with copy button",
        "List by prefix (ml_live_8f9a...), last used, revoked",
        "Revoke",
      ]}
    />
  );
}
