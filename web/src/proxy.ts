import { NextResponse } from "next/server";

export function proxy() {
  // TODO(M3): redirect to /login when the ml_session cookie is missing; the Go API
  // remains the authority for session validity and roles.
  return NextResponse.next();
}

export const config = {
  matcher: [
    "/dashboard/:path*",
    "/payment-links/:path*",
    "/payouts/:path*",
    "/statements/:path*",
    "/ledger/:path*",
    "/settings/:path*",
    "/sandbox/:path*",
    "/ops/:path*",
  ],
};
