"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { login, setToken } from "@/lib/api";

const MSG_ACCOUNT_INACTIVE = "帳號未啟用，請聯絡管理員";

export default function LoginPage() {
  const router = useRouter();
  const [usernameOrEmail, setUsernameOrEmail] = useState("");
  const [password, setPassword] = useState("");
  const [message, setMessage] = useState<{ type: "error"; text: string } | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setMessage(null);
    setLoading(true);
    try {
      const isEmail = usernameOrEmail.includes("@");
      const body = isEmail
        ? { email: usernameOrEmail, password }
        : { username: usernameOrEmail, password };
      const { token } = await login(body);
      setToken(token);
      router.push("/upload");
    } catch (err) {
      const msg = err instanceof Error ? err.message : "登入失敗";
      if (msg === MSG_ACCOUNT_INACTIVE) {
        setMessage({ type: "error", text: "帳號未啟用，請聯絡管理員" });
      } else if (msg === "invalid credentials") {
        setMessage({ type: "error", text: "帳號或密碼錯誤" });
      } else {
        setMessage({ type: "error", text: msg });
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex min-h-[calc(100vh-56px)] items-center justify-center p-4">
      <Card className="w-full max-w-md">
        <CardHeader>
          <CardTitle>登入</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={onSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="usernameOrEmail">使用者名稱或 Email</Label>
              <Input
                id="usernameOrEmail"
                type="text"
                value={usernameOrEmail}
                onChange={(e) => setUsernameOrEmail(e.target.value)}
                required
                autoComplete="username"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="password">密碼</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                autoComplete="current-password"
              />
            </div>
            {message && (
              <p className="text-sm text-destructive">{message.text}</p>
            )}
            <Button
              type="submit"
              className="w-full cursor-pointer transition-colors duration-200 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
              disabled={loading}
            >
              {loading ? "登入中…" : "登入"}
            </Button>
          </form>
          <p className="mt-4 text-center text-sm text-muted-foreground">
            尚未註冊？{" "}
            <Link
              href="/register"
              className="text-primary underline-offset-4 transition-colors duration-200 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 rounded cursor-pointer"
            >
              註冊
            </Link>
          </p>
        </CardContent>
      </Card>
    </div>
  );
}
