"use client";

import { FileText } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { AuthGuard } from "@/components/auth-guard";
import { ChatFloating } from "@/components/chat-floating";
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
      <div className="container max-w-4xl px-4 py-8 md:px-6">
        <h1 className="mb-6 text-2xl font-semibold text-foreground">PDF 列表</h1>
        {loading && <p className="text-muted-foreground">載入中…</p>}
        {error && <p className="text-destructive">{error}</p>}
        {!loading && !error && items.length === 0 && (
          <p className="text-muted-foreground">尚無 PDF，請先上傳。</p>
        )}
        {!loading && !error && items.length > 0 && (
          <ul className="space-y-3">
            {items.map((pdf) => (
              <li key={pdf.id}>
                <Link
                  href={`/pdfs/${pdf.id}`}
                  className="block cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 rounded-lg"
                >
                  <Card className="border-border bg-card transition-colors duration-200 hover:bg-muted/50">
                    <CardHeader className="py-4">
                      <CardTitle className="flex items-center gap-2 text-base font-medium text-foreground">
                        <FileText className="h-5 w-5 shrink-0 text-primary" aria-hidden />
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
      <ChatFloating />
    </AuthGuard>
  );
}
