"use client";

import { AuthGuard } from "@/components/auth-guard";

import { UploadForm } from "@/app/upload/upload-form";

export default function UploadPage() {
  return (
    <AuthGuard>
      <div className="container max-w-2xl px-4 py-8 md:px-6">
        <h1 className="mb-2 text-2xl font-semibold text-foreground">上傳 PDF</h1>
        <p className="mb-6 text-muted-foreground">
          選擇 PDF 檔案後送出，即可逐頁轉圖並擷取文字。
        </p>
        <UploadForm />
      </div>
    </AuthGuard>
  );
}
