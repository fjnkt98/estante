import { useEffect, useState } from "react";
import { userManager } from "../repository/auth";

let callbackStarted = false;

export function CallbackPage() {
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    if (callbackStarted) {
      return;
    }
    callbackStarted = true;
    void userManager
      .signinRedirectCallback()
      .then(() => {
        window.location.replace("/");
      })
      .catch((err: unknown) => {
        callbackStarted = false;
        setError(err instanceof Error ? err.message : "ログインに失敗しました");
      });
  }, []);
  return <main className="p-8">{error ?? "ログイン処理中です"}</main>;
}
