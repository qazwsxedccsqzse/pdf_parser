"use client";

import { FileText, List, LogIn, LogOut, Upload, UserPlus } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect } from "react";
import { Button } from "@/components/ui/button";
import { authStore } from "@/store/auth";

const navLinkClass =
  "inline-flex items-center gap-2 text-muted-foreground transition-colors duration-200 hover:text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 rounded-md cursor-pointer";

export function Nav() {
  const router = useRouter();
  const hasToken = authStore((state) => state.hasToken);

  useEffect(() => {
    authStore.getState().syncFromStorage();
  }, []);

  const handleLogout = useCallback(async () => {
    const { logout } = await import("@/lib/api");
    await logout();
    router.push("/login");
  }, [router]);

  return (
    <nav className="mx-4 mt-4 flex items-center justify-between rounded-xl border border-border bg-card px-4 py-3 shadow-none">
      <div className="flex items-center gap-6">
        <Link
          href="/"
          className="inline-flex items-center gap-2 font-semibold text-foreground transition-colors duration-200 hover:text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 rounded-md cursor-pointer"
        >
          <FileText className="h-5 w-5" aria-hidden />
          PDF 解析
        </Link>
        {hasToken && (
          <>
            <Link href="/upload" className={navLinkClass}>
              <Upload className="h-4 w-4" aria-hidden />
              上傳
            </Link>
            <Link href="/pdfs" className={navLinkClass}>
              <List className="h-4 w-4" aria-hidden />
              PDF 列表
            </Link>
          </>
        )}
      </div>
      <div className="flex items-center gap-2">
        {hasToken ? (
          <Button
            variant="outline"
            size="sm"
            onClick={handleLogout}
            className="cursor-pointer transition-colors duration-200 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          >
            <LogOut className="mr-1.5 h-4 w-4" aria-hidden />
            登出
          </Button>
        ) : (
          <>
            <Link href="/login">
              <Button
                variant="ghost"
                size="sm"
                className="cursor-pointer transition-colors duration-200 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
              >
                <LogIn className="mr-1.5 h-4 w-4" aria-hidden />
                登入
              </Button>
            </Link>
            <Link href="/register">
              <Button
                variant="outline"
                size="sm"
                className="cursor-pointer transition-colors duration-200 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
              >
                <UserPlus className="mr-1.5 h-4 w-4" aria-hidden />
                註冊
              </Button>
            </Link>
          </>
        )}
      </div>
    </nav>
  );
}
