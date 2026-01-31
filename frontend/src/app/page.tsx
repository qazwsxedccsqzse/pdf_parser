import { Eye, FileText, Image } from "lucide-react";
import Link from "next/link";
import { HomeCTA } from "./home-cta";

export default function Home() {
  return (
    <div className="flex min-h-[calc(100vh-56px)] flex-col items-center justify-center gap-10 p-6 md:p-8">
      <section className="flex max-w-xl flex-col items-center gap-4 text-center">
        <h1 className="text-3xl font-bold tracking-tight text-foreground md:text-4xl">
          PDF 解析服務
        </h1>
        <p className="text-lg text-muted-foreground">
          上傳 PDF 即可逐頁轉圖並取得文字內容。
        </p>
      </section>

      <ul className="flex max-w-md flex-col gap-4 text-left sm:flex-row sm:gap-6">
        <li className="flex items-start gap-3">
          <span className="rounded-md bg-primary/10 p-2 text-primary" aria-hidden>
            <Image className="h-5 w-5" />
          </span>
          <span className="text-muted-foreground">逐頁轉圖</span>
        </li>
        <li className="flex items-start gap-3">
          <span className="rounded-md bg-primary/10 p-2 text-primary" aria-hidden>
            <Eye className="h-5 w-5" />
          </span>
          <span className="text-muted-foreground">即時預覽</span>
        </li>
        <li className="flex items-start gap-3">
          <span className="rounded-md bg-primary/10 p-2 text-primary" aria-hidden>
            <FileText className="h-5 w-5" />
          </span>
          <span className="text-muted-foreground">文字擷取</span>
        </li>
      </ul>

      <section className="flex flex-col items-center gap-4">
        <HomeCTA />
        <p className="text-sm text-muted-foreground">
          已登入可從上方導覽進入「上傳」或「PDF 列表」。
        </p>
      </section>
    </div>
  );
}
