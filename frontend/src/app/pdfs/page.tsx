"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { AuthGuard } from "@/components/auth-guard";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { listPdfs, type ListPDFItem } from "@/lib/api";

function formatDate(iso: string): string {
  try {
    const d = new Date(iso);
    return d.toLocaleString("zh-TW");
  } catch {
    return iso;
  }
}

export default function PdfsPage() {
  const [items, setItems] = useState<ListPDFItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    listPdfs()
      .then((res) => {
        if (!cancelled) setItems(res.pdfs);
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
  }, []);

  return (
    <AuthGuard>
      <div className="container max-w-4xl py-8">
        <h1 className="mb-6 text-2xl font-semibold">PDF 列表</h1>
        {loading && <p className="text-muted-foreground">載入中…</p>}
        {error && <p className="text-destructive">{error}</p>}
        {!loading && !error && items.length === 0 && (
          <p className="text-muted-foreground">尚無 PDF，請先上傳。</p>
        )}
        {!loading && !error && items.length > 0 && (
          <ul className="space-y-3">
            {items.map((pdf) => (
              <li key={pdf.id}>
                <Link href={`/pdfs/${pdf.id}`} className="block">
                  <Card className="transition-colors hover:bg-muted/50">
                    <CardHeader className="py-4">
                      <CardTitle className="text-base font-medium">
                        {pdf.filename}
                      </CardTitle>
                    </CardHeader>
                    <CardContent className="py-0 pb-4 text-sm text-muted-foreground">
                      {pdf.total_pages} 頁 · 建立於 {formatDate(pdf.created_at)} ·{" "}
                      {pdf.status}
                    </CardContent>
                  </Card>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </AuthGuard>
  );
}
