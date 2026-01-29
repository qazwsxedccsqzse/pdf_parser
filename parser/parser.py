#!/usr/bin/env python3
"""
PDF→圖、圖→文服務，供 Go API 以 subprocess 呼叫。
stdout 一律輸出單行 JSON；錯誤時 pdf-to-images 回傳 {"error": "..."} 且 exit 非 0，
image-to-text 回傳 {"text": ""} 且 exit 0。
"""
import argparse
import base64
import json
import os
import sys


def pdf_to_images(pdf_path: str, out_dir: str) -> None:
    try:
        from pdf2image import convert_from_path
    except ImportError:
        out = json.dumps({"error": "pdf2image not installed; pip install pdf2image"})
        print(out, flush=True)
        sys.exit(1)

    if not os.path.isfile(pdf_path):
        out = json.dumps({"error": f"PDF not found: {pdf_path}"})
        print(out, flush=True)
        sys.exit(1)
    os.makedirs(out_dir, exist_ok=True)

    try:
        images = convert_from_path(pdf_path)
    except Exception as e:
        out = json.dumps({"error": str(e)})
        print(out, flush=True)
        sys.exit(1)

    filenames = []
    for i, img in enumerate(images, start=1):
        name = f"page_{i}.png"
        path = os.path.join(out_dir, name)
        img.save(path, "PNG")
        filenames.append(name)

    out = json.dumps({"filenames": filenames}, ensure_ascii=False)
    print(out, flush=True)


def image_to_text(image_path: str) -> None:
    if not os.path.isfile(image_path):
        print(json.dumps({"text": ""}), flush=True)
        return

    api_key = os.environ.get("OPENAI_API_KEY")
    if not api_key:
        print(json.dumps({"text": ""}), flush=True)
        return

    try:
        from openai import OpenAI
    except ImportError:
        print(json.dumps({"text": ""}), flush=True)
        return

    try:
        client = OpenAI(api_key=api_key)
        with open(image_path, "rb") as f:
            b64 = base64.standard_b64encode(f.read()).decode("ascii")
        response = client.chat.completions.create(
            model="gpt-4o",
            messages=[
                {
                    "role": "user",
                    "content": [
                        {
                            "type": "text",
                            "text": "Describe or transcribe all text visible in this image. If there is no text, reply with an empty string.",
                        },
                        {"type": "image_url", "image_url": {"url": f"data:image/png;base64,{b64}"}},
                    ],
                }
            ],
            max_tokens=1024,
        )
        text = (response.choices[0].message.content or "").strip()
    except Exception:
        text = ""

    print(json.dumps({"text": text}, ensure_ascii=False), flush=True)


def main() -> None:
    parser = argparse.ArgumentParser(description="PDF→圖、圖→文")
    sub = parser.add_subparsers(dest="cmd", required=True)

    p_pdf = sub.add_parser("pdf-to-images")
    p_pdf.add_argument("--pdf", required=True, help="Absolute path to PDF")
    p_pdf.add_argument("--out", required=True, help="Absolute path to output directory")

    p_img = sub.add_parser("image-to-text")
    p_img.add_argument("--image", required=True, help="Absolute path to image")

    args = parser.parse_args()
    if args.cmd == "pdf-to-images":
        pdf_to_images(args.pdf, args.out)
    else:
        image_to_text(args.image)


if __name__ == "__main__":
    main()
