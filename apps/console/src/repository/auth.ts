import { UserManager, WebStorageStateStore } from "oidc-client-ts";

const authority = import.meta.env.VITE_COGNITO_AUTHORITY ?? "http://localhost:4566/local";
const clientId = import.meta.env.VITE_COGNITO_CLIENT_ID ?? "local";
const redirectUri = import.meta.env.VITE_COGNITO_REDIRECT_URI ?? "http://localhost:5173/callback";

export const userManager = new UserManager({
  authority,
  client_id: clientId,
  redirect_uri: redirectUri,
  response_type: "code",
  scope: "openid email profile",
  automaticSilentRenew: false,
  userStore: new WebStorageStateStore({ store: window.localStorage }),
  metadata: {
    issuer: authority,
    authorization_endpoint: "http://localhost:4566/cognito-idp/oauth2/authorize",
    token_endpoint: "http://localhost:4566/cognito-idp/oauth2/token",
    jwks_uri: `${authority}/.well-known/jwks.json`,
    end_session_endpoint: "http://localhost:4566/cognito-idp/logout",
  },
});

export async function currentAccessToken(): Promise<string | null> {
  const user = await userManager.getUser();
  return user?.access_token ?? null;
}
