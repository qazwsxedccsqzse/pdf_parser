import Link from "next/link";

export default function Home() {
  return (
    <div className="flex min-h-[calc(100vh-56px)] flex-col items-center justify-center gap-6 p-4">
      <h1 className="text-2xl font-semibold">PDF 解析服務</h1>
      <p className="text-muted-foreground text-center">
        上傳 PDF 即可逐頁轉圖並取得文字內容。
      </p>
      <div className="flex gap-4">
        <Link
          href="/login"
          className="inline-flex h-9 items-center justify-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground shadow transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          登入
        </Link>
        <Link
          href="/register"
          className="inline-flex h-9 items-center justify-center rounded-md border border-input bg-background px-4 py-2 text-sm font-medium shadow-sm transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          註冊
        </Link>
      </div>
      <p className="text-sm text-muted-foreground">
        已登入可從上方導覽進入「上傳」或「PDF 列表」。
      </p>
    </div>
  );
}
