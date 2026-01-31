"use client";

import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { AuthGuard } from "@/components/auth-guard";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { getPdfDetail, getToken, redirectToLoginOn401, type PDFDetailRes } from "@/lib/api";

export default function PdfDetailPage() {
  const params = useParams();
  const id = typeof params.id === "string" ? params.id : "";
  const [detail, setDetail] = useState<PDFDetailRes | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const numId = parseInt(id, 10);
    if (Number.isNaN(numId) || numId <= 0) {
      setError("無效的 PDF ID");
      setLoading(false);
      return;
    }
    let cancelled = false;
    getPdfDetail(numId)
      .then((res) => {
        if (!cancelled) setDetail(res);
      })
      .catch((err) => {
        if (!cancelled) setError(err instanceof Error ? err.message : "載入失敗");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [id]);

  return (
    <AuthGuard>
      <div className="container max-w-4xl px-4 py-8 md:px-6">
        <div className="mb-6 flex items-center gap-4">
          <Link href="/pdfs" className="inline-flex min-h-[44px] min-w-[44px] items-center">
            <Button
              variant="ghost"
              size="sm"
              className="min-h-[44px] min-w-[44px] cursor-pointer transition-colors duration-200 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
            >
              <ArrowLeft className="mr-1.5 h-4 w-4" aria-hidden />
              PDF 列表
            </Button>
          </Link>
        </div>
        {loading && <p className="text-sm text-muted-foreground">載入中…</p>}
        {error && <p className="text-destructive">{error}</p>}
        {!loading && !error && detail && (
          <div className="space-y-6">
            <h1 className="text-xl font-semibold text-foreground sm:text-2xl">
              {detail.filename}
            </h1>
            <p className="text-sm text-muted-foreground sm:text-base">
              共 {detail.total_pages} 頁
            </p>
            <div className="space-y-6 md:space-y-8">
              {detail.image_urls.map((imageUrl, i) => {
                const titleId = `page-${i}-title`;
                return (
                  <section
                    key={i}
                    aria-labelledby={titleId}
                    className="rounded-xl border border-border bg-card"
                  >
                    <Card className="border-0 bg-transparent shadow-none">
                      <CardHeader className="p-4 sm:p-5 md:p-6">
                        <h2
                          id={titleId}
                          className="inline-block rounded-full bg-primary/10 px-3 py-1 text-sm font-medium text-primary"
                        >
                          第 {i + 1} 頁
                        </h2>
                      </CardHeader>
                      <CardContent className="space-y-4 p-4 pt-0 sm:p-5 sm:pt-0 md:p-6 md:pt-0">
                        <div className="overflow-hidden rounded-lg bg-muted/30">
                          {/* eslint-disable-next-line @next/next/no-img-element */}
                          <img
                            src={imageUrl}
                            alt={`第 ${i + 1} 頁`}
                            className="h-auto max-h-56 w-full max-w-full object-contain sm:max-h-72 md:max-h-96"
                          />
                        </div>
                        {detail.text_urls[i] && (
                          <div>
                            <p className="mb-2 text-sm font-medium text-foreground">
                              對應文字
                            </p>
                            <TextContent url={detail.text_urls[i]} />
                          </div>
                        )}
                      </CardContent>
                    </Card>
                  </section>
                );
              })}
            </div>
          </div>
        )}
      </div>
    </AuthGuard>
  );
}

function TextContent({ url }: { url: string }) {
  const [text, setText] = useState<string>("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    const token = getToken();
    fetch(url, {
      headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    })
      .then((res) => {
        if (!res.ok && res.status === 401) {
          redirectToLoginOn401();
          return "";
        }
        return res.text();
      })
      .then((t) => {
        if (!cancelled) setText(t);
      })
      .catch(() => {
        if (!cancelled) setText("（無法載入文字）");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [url]);

  if (loading) {
    return (
      <p className="text-sm text-muted-foreground animate-pulse">載入中…</p>
    );
  }
  return (
    <pre className="max-h-40 overflow-auto rounded-md border border-border bg-muted p-3 text-sm text-foreground whitespace-pre-wrap sm:max-h-48 sm:p-4">
      {text || "（無內容）"}
    </pre>
  );
}
