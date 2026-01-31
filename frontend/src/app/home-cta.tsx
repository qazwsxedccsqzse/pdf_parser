"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { getToken } from "@/lib/api";

const btnClass =
  "inline-flex h-10 items-center justify-center rounded-md px-5 py-2 text-sm font-medium transition-colors duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 cursor-pointer";

export function HomeCTA() {
  const [hasToken, setHasToken] = useState(false);

  useEffect(() => {
    setHasToken(!!getToken());
  }, []);

  if (hasToken) {
    return (
      <Link href="/upload">
        <Button
          size="lg"
          className={`${btnClass} bg-primary text-primary-foreground hover:bg-primary/90`}
        >
          開始使用
        </Button>
      </Link>
    );
  }

  return (
    <div className="flex flex-col items-center gap-4 sm:flex-row">
      <Link href="/upload">
        <Button
          size="lg"
          className={`${btnClass} bg-primary text-primary-foreground hover:bg-primary/90`}
        >
          開始使用
        </Button>
      </Link>
      <div className="flex gap-3">
        <Link href="/login">
          <Button
            variant="outline"
            size="lg"
            className={btnClass}
          >
            登入
          </Button>
        </Link>
        <Link href="/register">
          <Button
            variant="outline"
            size="lg"
            className={btnClass}
          >
            註冊
          </Button>
        </Link>
      </div>
    </div>
  );
}
