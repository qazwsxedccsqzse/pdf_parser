"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { AuthGuard } from "@/components/auth-guard";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { getPdfDetail, getToken, type PDFDetailRes } from "@/lib/api";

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
      <div className="container max-w-4xl py-8">
        <div className="mb-6 flex items-center gap-4">
          <Link href="/pdfs">
            <Button variant="ghost" size="sm">
              ← PDF 列表
            </Button>
          </Link>
        </div>
        {loading && <p className="text-muted-foreground">載入中…</p>}
        {error && <p className="text-destructive">{error}</p>}
        {!loading && !error && detail && (
          <div className="space-y-6">
            <h1 className="text-2xl font-semibold">{detail.filename}</h1>
            <p className="text-muted-foreground">共 {detail.total_pages} 頁</p>
            <div className="space-y-8">
              {detail.image_urls.map((imageUrl, i) => (
                <Card key={i}>
                  <CardHeader>
                    <CardTitle className="text-base">第 {i + 1} 頁</CardTitle>
                  </CardHeader>
                  <CardContent className="space-y-4">
                    <div>
                      {/* eslint-disable-next-line @next/next/no-img-element */}
                      <img
                        src={imageUrl}
                        alt={`第 ${i + 1} 頁`}
                        className="max-h-96 w-auto rounded border object-contain"
                      />
                    </div>
                    {detail.text_urls[i] && (
                      <div>
                        <p className="mb-2 text-sm font-medium">對應文字</p>
                        <TextContent url={detail.text_urls[i]} />
                      </div>
                    )}
                  </CardContent>
                </Card>
              ))}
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
      .then((res) => res.text())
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

  if (loading) return <p className="text-muted-foreground">載入中…</p>;
  return (
    <pre className="max-h-48 overflow-auto rounded border bg-muted p-3 text-sm whitespace-pre-wrap">
      {text || "（無內容）"}
    </pre>
  );
}
