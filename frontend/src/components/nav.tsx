"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { getToken } from "@/lib/api";

export function Nav() {
  const router = useRouter();
  const [hasToken, setHasToken] = useState(false);

  useEffect(() => {
    setHasToken(!!getToken());
  }, []);

  const handleLogout = useCallback(async () => {
    const { logout } = await import("@/lib/api");
    await logout();
    setHasToken(false);
    router.push("/login");
  }, [router]);

  return (
    <nav className="flex items-center justify-between border-b px-4 py-3">
      <div className="flex items-center gap-4">
        <Link href="/" className="font-semibold text-foreground">
          PDF 解析
        </Link>
        {hasToken && (
          <>
            <Link href="/upload" className="text-muted-foreground hover:text-foreground">
              上傳
            </Link>
            <Link href="/pdfs" className="text-muted-foreground hover:text-foreground">
              PDF 列表
            </Link>
          </>
        )}
      </div>
      <div>
        {hasToken ? (
          <Button variant="outline" size="sm" onClick={handleLogout}>
            登出
          </Button>
        ) : (
          <>
            <Link href="/login">
              <Button variant="ghost" size="sm">
                登入
              </Button>
            </Link>
            <Link href="/register">
              <Button variant="outline" size="sm">
                註冊
              </Button>
            </Link>
          </>
        )}
      </div>
    </nav>
  );
}
