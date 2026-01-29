#!/usr/bin/env python3
"""
MCP Server：JWT 驗證與 list_pdf 工具。
與 API 共用 JWT_SECRET；list_pdf 需傳入 JWT，驗證後呼叫 API 取得該用戶所有 PDF（含 image_urls、text_urls）。
"""
import os
from pathlib import Path

try:
    from dotenv import load_dotenv
except ImportError:
    def load_dotenv(_path=None):  # noqa: ARG001
        pass

_env_path = Path(__file__).resolve().parent / ".env"
if _env_path.is_file():
    load_dotenv(_env_path)

import jwt
import requests
from mcp.server.fastmcp import FastMCP

mcp = FastMCP("pdf_parser_list_pdf", json_response=True)

JWT_SECRET = os.getenv("JWT_SECRET", "")
API_BASE_URL = (os.getenv("API_BASE_URL") or "http://localhost:8080").rstrip("/")


def _verify_token(token: str) -> int:
    """驗證 JWT，回傳 user_id (sub)。無效或過期則 raise ValueError。"""
    if not JWT_SECRET:
        raise ValueError("JWT_SECRET not configured")
    try:
        payload = jwt.decode(
            token,
            JWT_SECRET,
            algorithms=["HS256"],
            options={"require": ["sub", "exp"]},
        )
    except jwt.InvalidTokenError as e:
        raise ValueError(f"invalid or expired token: {e}") from e
    sub = payload.get("sub")
    if sub is None:
        raise ValueError("missing sub in token")
    if isinstance(sub, float):
        return int(sub)
    return int(sub)


@mcp.tool()
def list_pdf(token: str) -> list[dict]:
    """
    列出該用戶所有 PDF。需傳入有效的 JWT（與後端登入或 CLI -t 簽發的 token 一致）。
    回傳每筆：id, filename, total_pages, image_urls, text_urls（順序與頁序一致）。
    """
    if not token or not token.strip():
        raise ValueError("token is required")
    try:
        _verify_token(token.strip())
    except ValueError as e:
        raise ValueError(f"JWT invalid or expired: {e}") from e
    if not API_BASE_URL:
        raise ValueError("API_BASE_URL not configured")

    headers = {"Authorization": f"Bearer {token.strip()}"}
    list_url = f"{API_BASE_URL}/api/v1/pdfs"
    try:
        r = requests.get(list_url, headers=headers, timeout=30)
    except requests.RequestException as e:
        raise RuntimeError(f"api request failed: {e}") from e
    if r.status_code == 401:
        raise ValueError("unauthorized or invalid token")
    if r.status_code != 200:
        raise RuntimeError(f"api returned {r.status_code}")
    data = r.json()
    pdfs = data.get("pdfs") or []
    result = []
    for item in pdfs:
        pdf_id = item.get("id")
        if pdf_id is None:
            continue
        detail_url = f"{API_BASE_URL}/api/v1/pdfs/{pdf_id}"
        try:
            dr = requests.get(detail_url, headers=headers, timeout=30)
        except requests.RequestException as e:
            result.append({
                "id": pdf_id,
                "filename": item.get("filename", ""),
                "total_pages": item.get("total_pages", 0),
                "error": str(e),
            })
            continue
        if dr.status_code != 200:
            result.append({
                "id": pdf_id,
                "filename": item.get("filename", ""),
                "total_pages": item.get("total_pages", 0),
                "error": f"detail {dr.status_code}",
            })
            continue
        detail = dr.json()
        result.append({
            "id": detail.get("id", pdf_id),
            "filename": detail.get("filename", ""),
            "total_pages": detail.get("total_pages", 0),
            "image_urls": detail.get("image_urls") or [],
            "text_urls": detail.get("text_urls") or [],
        })
    return result


if __name__ == "__main__":
    mcp.run(transport="stdio")
