"use client";

import { AuthGuard } from "@/components/auth-guard";

import { UploadForm } from "@/app/upload/upload-form";

export default function UploadPage() {
  return (
    <AuthGuard>
      <div className="container max-w-2xl py-8">
        <h1 className="mb-6 text-2xl font-semibold">上傳 PDF</h1>
        <UploadForm />
      </div>
    </AuthGuard>
  );
}
