"use client";

import { MessageCircle, Send, X } from "lucide-react";
import { useCallback, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { sendChatMessage } from "@/lib/api";
import { cn } from "@/lib/utils";

const MAX_MESSAGE_LEN = 4096;

interface ChatMessageRow {
  role: "user" | "assistant";
  content: string;
}

export function ChatFloating() {
  const [open, setOpen] = useState(false);
  const [messages, setMessages] = useState<ChatMessageRow[]>([]);
  const [input, setInput] = useState("");
  const [streaming, setStreaming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const abortRef = useRef<(() => void) | null>(null);
  const listRef = useRef<HTMLDivElement>(null);

  const scrollToBottom = useCallback(() => {
    listRef.current?.scrollTo({ top: listRef.current.scrollHeight, behavior: "smooth" });
  }, []);

  const handleSend = useCallback(() => {
    const text = input.trim();
    if (!text || streaming) return;
    if (text.length > MAX_MESSAGE_LEN) {
      setError(`訊息長度不可超過 ${MAX_MESSAGE_LEN} 字元`);
      return;
    }
    setInput("");
    setError(null);
    setMessages((prev) => [...prev, { role: "user", content: text }, { role: "assistant", content: "" }]);
    setStreaming(true);
    setTimeout(scrollToBottom, 0);

    abortRef.current = sendChatMessage(text, {
      onChunk(content) {
        setMessages((prev) => {
          const next = [...prev];
          const last = next[next.length - 1];
          if (last?.role === "assistant") {
            next[next.length - 1] = { ...last, content: last.content + content };
          }
          return next;
        });
        setTimeout(scrollToBottom, 0);
      },
      onDone() {
        setStreaming(false);
        abortRef.current = null;
        setTimeout(scrollToBottom, 0);
      },
      onError(err) {
        setError(err.message);
        setStreaming(false);
        setMessages((prev) => {
          const next = [...prev];
          const last = next[next.length - 1];
          if (last?.role === "assistant" && last.content === "") {
            next[next.length - 1] = { ...last, content: `錯誤：${err.message}` };
          }
          return next;
        });
        abortRef.current = null;
      },
    });
  }, [input, streaming, scrollToBottom]);

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (e.key === "Enter" && !e.shiftKey) {
        e.preventDefault();
        handleSend();
      }
    },
    [handleSend]
  );

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        className="fixed bottom-4 right-4 z-50 flex h-12 w-12 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-lg transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
        aria-label={open ? "關閉聊天" : "開啟聊天"}
      >
        {open ? <X className="h-5 w-5" /> : <MessageCircle className="h-5 w-5" />}
      </button>

      {open && (
        <div
          className="fixed bottom-20 right-4 z-50 flex w-[min(24rem,calc(100vw-2rem))] flex-col rounded-lg border border-border bg-card shadow-lg"
          role="dialog"
          aria-label="聊天視窗"
        >
          <div className="border-b border-border px-3 py-2 text-sm font-medium text-foreground">
            與 AI 對話
          </div>
          <div
            ref={listRef}
            className="flex max-h-80 min-h-48 flex-col gap-2 overflow-y-auto p-3"
          >
            {messages.length === 0 && (
              <p className="text-sm text-muted-foreground">輸入訊息後按送出或 Enter。</p>
            )}
            {messages.map((msg, i) => (
              <div
                key={i}
                className={cn(
                  "rounded-lg px-3 py-2 text-sm",
                  msg.role === "user"
                    ? "ml-8 bg-primary/10 text-foreground"
                    : "mr-8 bg-muted text-foreground"
                )}
              >
                {msg.content || (msg.role === "assistant" && streaming ? "…" : "")}
              </div>
            ))}
          </div>
          {error && (
            <p className="px-3 py-1 text-sm text-destructive" role="alert">
              {error}
            </p>
          )}
          <div className="flex gap-2 border-t border-border p-3">
            <Input
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="輸入訊息…"
              disabled={streaming}
              className="flex-1"
              maxLength={MAX_MESSAGE_LEN}
            />
            <Button
              type="button"
              size="icon"
              onClick={handleSend}
              disabled={streaming || !input.trim()}
              aria-label="送出"
            >
              <Send className="h-4 w-4" />
            </Button>
          </div>
        </div>
      )}
    </>
  );
}
