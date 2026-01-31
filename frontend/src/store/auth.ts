import { create } from "zustand";
import { TOKEN_KEY } from "@/lib/auth-constants";

interface AuthState {
  hasToken: boolean;
  setHasToken: (value: boolean) => void;
  syncFromStorage: () => void;
}

export const authStore = create<AuthState>((set) => ({
  hasToken: false,
  setHasToken: (value) => set({ hasToken: value }),
  syncFromStorage: () => {
    if (typeof window === "undefined") return;
    set({ hasToken: !!localStorage.getItem(TOKEN_KEY) });
  },
}));
