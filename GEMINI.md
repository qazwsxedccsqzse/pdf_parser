# PDF Parser Project

## Project Overview
This project is a comprehensive solution for parsing PDF documents, converting them to images, and extracting text content. It includes a web interface for user interaction, a backend API for management, and an AI/MCP service for intelligent processing.

## Architecture

The project is structured as a monorepo with distinct services:

*   **Frontend:** Single Page Application (SPA).
    *   **Tech Stack:** React, Tailwind CSS.
    *   **UI Library:** Shadcn UI.
    *   **Features:** User authentication, streamed PDF upload, real-time progress visualization, processed file gallery.

*   **Backend API:**
    *   **Tech Stack:** Golang.
    *   **Database:** PostgreSQL (using GORM).
    *   **Role:** User management, upload handling, orchestration of processing tasks, file serving.

*   **AI / MCP Service:**
    *   **Tech Stack:** Python.
    *   **Role:** PDF to Image conversion, Text Extraction (LLM/OCR), Model Context Protocol (MCP) server integration.
    *   **Key Features:** `list_pdf` tool for MCP.

*   **CLI Tool:**
    *   **Functionality:** Local PDF processing (`-i` input, `-o` output), User Token generation (`-t` uid).

*   **Storage:**
    *   Local file system storage for PDFs, images, and text files.
    *   Organized by User ID.
    *   Database records for metadata and content indexing.

## implementation Status
**Current Phase:** Initialization / Specification.
The project currently contains specifications (`doc/spec.md`) and agent configuration artifacts. The source code implementation for the services has not yet been established.

## Development Requirements (from Spec)

1.  **Directory Structure:**
    *   Separate directories for Frontend, Backend API, and MCP/AI Service.
    *   Root-level scripts to launch individual or all services.

2.  **Key Functionalities:**
    *   **Streaming:** Uploads must support streaming.
    *   **Real-time Updates:** Frontend must reflect page-by-page processing progress.
    *   **Authentication:** JWT-based auth (Web & MCP).

3.  **Commands (To Be Implemented):**
    *   Root level start scripts (e.g., `make start-all`, `npm run dev:all`).
    *   CLI entry points.

## References
*   Full Specification: `doc/spec.md`
