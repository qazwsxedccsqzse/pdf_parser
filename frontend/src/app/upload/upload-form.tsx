"use client";

import { useCallback, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { subscribeJobEvents, uploadPdf } from "@/lib/api";

export function UploadForm() {
  const [file, setFile] = useState<File | null>(null);
  const [uploading, setUploading] = useState(false);
  const [message, setMessage] = useState<{ type: "error" | "success"; text: string } | null>(null);
  const [currentPage, setCurrentPage] = useState<number | null>(null);
  const [totalPages, setTotalPages] = useState<number | null>(null);
  const [pageImageUrl, setPageImageUrl] = useState<string | null>(null);
  const [pageText, setPageText] = useState<string>("");
  const [done, setDone] = useState(false);
  const abortRef = useRef<(() => void) | null>(null);

  const resetProgress = useCallback(() => {
    abortRef.current?.();
    abortRef.current = null;
    setCurrentPage(null);
    setTotalPages(null);
    setPageImageUrl(null);
    setPageText("");
    setDone(false);
    setMessage(null);
  }, []);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!file) {
      setMessage({ type: "error", text: "請選擇 PDF 檔案" });
      return;
    }
    setUploading(true);
    resetProgress();
    try {
      const { job_id } = await uploadPdf(file);
      abortRef.current = await subscribeJobEvents(job_id, {
        onPage: (data) => {
          setCurrentPage(data.page);
          setTotalPages((prev) => Math.max(prev ?? 0, data.page));
          setPageImageUrl(data.image_url ?? null);
          setPageText(data.text ?? "");
        },
        onEnd: () => {
          setDone(true);
          setMessage({ type: "success", text: "處理完成" });
        },
        onError: (err) => {
          setMessage({ type: "error", text: err.message });
        },
      });
    } catch (err) {
      setMessage({
        type: "error",
        text: err instanceof Error ? err.message : "上傳失敗",
      });
    } finally {
      setUploading(false);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>選擇 PDF</CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <form onSubmit={onSubmit} className="space-y-4">
          <div>
            <input
              type="file"
              accept=".pdf,application/pdf"
              onChange={(e) => {
                const f = e.target.files?.[0];
                setFile(f ?? null);
                resetProgress();
              }}
              className="block w-full text-sm text-muted-foreground file:mr-4 file:rounded-md file:border-0 file:bg-primary file:px-4 file:py-2 file:text-primary-foreground file:text-sm file:font-medium"
            />
          </div>
          {message && (
            <p
              className={
                message.type === "success"
                  ? "text-sm text-green-600 dark:text-green-400"
                  : "text-sm text-destructive"
              }
            >
              {message.text}
            </p>
          )}
          <Button type="submit" disabled={uploading || !file}>
            {uploading ? "上傳中…" : "上傳"}
          </Button>
        </form>

        {(currentPage !== null || done) && (
          <div className="mt-6 space-y-4 border-t pt-6">
            <h2 className="font-semibold">即時進度</h2>
            {currentPage !== null && (
              <p className="text-muted-foreground">
                目前第 {currentPage} 頁
                {totalPages !== null ? ` / 共 ${totalPages} 頁` : ""}
              </p>
            )}
            <div className="h-2 w-full overflow-hidden rounded-full bg-secondary">
              <div
                className="h-full bg-primary transition-all duration-300"
                style={{
                  width:
                    currentPage !== null && totalPages != null && totalPages > 0
                      ? `${(currentPage / totalPages) * 100}%`
                      : currentPage !== null
                        ? "50%"
                        : "0%",
                }}
              />
            </div>
            {pageImageUrl && (
              <div>
                <p className="mb-2 text-sm font-medium">該頁圖片</p>
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img
                  src={pageImageUrl}
                  alt={`第 ${currentPage ?? ""} 頁`}
                  className="max-h-64 w-auto rounded border object-contain"
                />
              </div>
            )}
            {pageText && (
              <div>
                <p className="mb-2 text-sm font-medium">該頁轉譯文字</p>
                <pre className="max-h-48 overflow-auto rounded border bg-muted p-3 text-sm whitespace-pre-wrap">
                  {pageText}
                </pre>
              </div>
            )}
            {done && (
              <Button
                variant="outline"
                onClick={() => {
                  resetProgress();
                  setFile(null);
                }}
              >
                再傳一次
              </Button>
            )}
          </div>
        )}
      </CardContent>
    </Card>
  );
}
