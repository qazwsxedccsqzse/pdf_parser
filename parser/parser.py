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
import random
import re
import sys
import time
from pathlib import Path

try:
    from dotenv import load_dotenv
except ImportError:
    def load_dotenv(_path=None):  # noqa: ARG001
        pass

_parser_dir = Path(__file__).resolve().parent
_env_paths = [_parser_dir / ".env"]
for _p in _env_paths:
    if _p.is_file():
        load_dotenv(_p)

# 429 rate-limit retry (call_gemini)
DEFAULT_MAX_RETRIES = 3
DEFAULT_INITIAL_DELAY_SEC = 2
DEFAULT_MAX_DELAY_SEC = 60
BACKOFF_MULTIPLIER = 2


def _is_retryable_rate_limit(exc: BaseException) -> bool:
    if getattr(exc, "status_code", None) == 429:
        return True
    if getattr(exc, "code", None) is not None:
        # gRPC RESOURCE_EXHAUSTED often maps to 429
        if "RESOURCE_EXHAUSTED" in str(getattr(exc, "code", "")):
            return True
    msg = str(exc).lower()
    return "429" in str(exc) or "rate" in msg or "resource_exhausted" in msg


def _backoff_delay_sec(
    attempt: int,
    initial_delay: float,
    max_delay: float,
    multiplier: float,
) -> float:
    delay = min(initial_delay * (multiplier ** attempt), max_delay)
    return delay * (0.5 + random.random())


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

    for i, img in enumerate(images, start=1):
        name = f"page_{i}.png"
        path = os.path.join(out_dir, name)
        img.save(path, "PNG")
        print(json.dumps({"page": i, "filename": name}), flush=True)

    print(json.dumps({"done": True}), flush=True)


def call_openai(image_path: str) -> str:
    api_key = os.getenv("OPENAI_API_KEY")
    if not api_key:
        return ""
    try:
        from openai import OpenAI
    except ImportError:
        return ""
    max_retries = _parse_int_env("OPENAI_RATE_LIMIT_MAX_RETRIES", DEFAULT_MAX_RETRIES)
    initial_delay = _parse_float_env("OPENAI_RATE_LIMIT_INITIAL_DELAY_SEC", DEFAULT_INITIAL_DELAY_SEC)
    max_delay = _parse_float_env("OPENAI_RATE_LIMIT_MAX_DELAY_SEC", DEFAULT_MAX_DELAY_SEC)
    client = OpenAI(api_key=api_key)
    with open(image_path, "rb") as f:
        b64 = base64.standard_b64encode(f.read()).decode("ascii")
    for attempt in range(1 + max_retries):
        try:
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
            return (response.choices[0].message.content or "").strip()
        except Exception as e:
            log_path = _parser_dir / "err_log.txt"
            filename = os.path.basename(image_path)
            try:
                with open(log_path, "a", encoding="utf-8") as f:
                    f.write(f"{filename}\t{str(e)}\n")
            except OSError:
                print(f"call_openai: failed to write err_log: {log_path}", file=sys.stderr)
            if not _is_retryable_rate_limit(e):
                print(f"call_openai: {e}", file=sys.stderr)
                return ""
            if attempt == max_retries:
                print(f"call_openai: 429 rate limit, max retries ({max_retries}) exceeded", file=sys.stderr)
                return ""
            delay = _backoff_delay_sec(attempt, initial_delay, max_delay, BACKOFF_MULTIPLIER)
            print(f"call_openai: 429 rate limit, retry {attempt + 1}/{max_retries} after {delay:.1f}s", file=sys.stderr)
            time.sleep(delay)
    return ""


def _parse_int_env(key: str, default: int) -> int:
    val = os.getenv(key)
    if val is None or val == "":
        return default
    try:
        return max(0, int(val))
    except ValueError:
        return default


def _parse_float_env(key: str, default: float) -> float:
    val = os.getenv(key)
    if val is None or val == "":
        return default
    try:
        return max(0.0, float(val))
    except ValueError:
        return default


def call_gemini(image_path: str) -> str:
    api_key = os.getenv("GEMINI_API_KEY") or os.getenv("GOOGLE_API_KEY")
    if not api_key:
        return ""
    try:
        from google import genai
        from google.genai import types
    except ImportError:
        return ""
    max_retries = _parse_int_env("GEMINI_RATE_LIMIT_MAX_RETRIES", DEFAULT_MAX_RETRIES)
    initial_delay = _parse_float_env("GEMINI_RATE_LIMIT_INITIAL_DELAY_SEC", DEFAULT_INITIAL_DELAY_SEC)
    max_delay = _parse_float_env("GEMINI_RATE_LIMIT_MAX_DELAY_SEC", DEFAULT_MAX_DELAY_SEC)
    client = genai.Client(api_key=api_key)
    model = os.getenv("GEMINI_IMAGE_MODEL", "gemini-2.0-flash")
    with open(image_path, "rb") as f:
        image_bytes = f.read()
    for attempt in range(1 + max_retries):
        try:
            response = client.models.generate_content(
                model=model,
                contents=[
                    "Describe or transcribe all text visible in this image. If there is no text, reply with an empty string.",
                    types.Part.from_bytes(data=image_bytes, mime_type="image/png"),
                ],
            )
            return (response.text or "").strip()
        except Exception as e:
            log_path = _parser_dir / "err_log.txt"
            filename = os.path.basename(image_path)
            try:
                with open(log_path, "a", encoding="utf-8") as f:
                    f.write(f"{filename}\t{str(e)}\n")
            except OSError:
                print(f"call_gemini: failed to write err_log: {log_path}", file=sys.stderr)
            if not _is_retryable_rate_limit(e):
                print(f"call_gemini: {e}", file=sys.stderr)
                return ""
            if attempt == max_retries:
                print(f"call_gemini: 429 rate limit, max retries ({max_retries}) exceeded", file=sys.stderr)
                return ""
            delay = _backoff_delay_sec(attempt, initial_delay, max_delay, BACKOFF_MULTIPLIER)
            print(f"call_gemini: 429 rate limit, retry {attempt + 1}/{max_retries} after {delay:.1f}s", file=sys.stderr)
            time.sleep(delay)


def call_ocr(image_path: str) -> str:
    try:
        import pytesseract
        from PIL import Image
    except ImportError:
        return ""
    try:
        image = Image.open(image_path)
        lang = os.getenv("OCR_LANG", "chi_tra")
        text = pytesseract.image_to_string(image, lang=lang)
        return re.sub(r'[ \t\r\f\v]+', '', (text or '')).strip()
    except Exception as e:
        log_path = _parser_dir / "err_log.txt"
        filename = os.path.basename(image_path)
        try:
            with open(log_path, "a", encoding="utf-8") as f:
                f.write(f"{filename}\t{str(e)}\n")
        except OSError:
            print(f"call_ocr: failed to write err_log: {log_path}", file=sys.stderr)
        return ""


def call_local(image_path: str) -> str:
    return ""


def call_grok(image_path: str) -> str:
    return ""


_PROVIDERS = {
    "openai": call_openai,
    "gemini": call_gemini,
    "ocr": call_ocr,
    "local": call_local,
    "grok": call_grok,
}


def image_to_text(image_path: str) -> None:
    if not os.path.isfile(image_path):
        print(json.dumps({"text": ""}), flush=True)
        return
    provider_name = os.getenv("IMAGE_TO_TEXT_PROVIDER", "openai")
    fn = _PROVIDERS.get(provider_name, call_openai)
    text = fn(image_path)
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
