"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import { useRouter } from "next/navigation";
import {
  clearStoredActiveOrgId,
  clearStoredToken,
  clearStoredUser,
  getStoredActiveOrgId,
  getStoredToken,
  getStoredUser,
  setStoredActiveOrgId,
  setStoredToken,
  setStoredUser,
} from "@/lib/auth-storage";
import type { User } from "@/types/api";

interface AuthContextValue {
  token: string | null;
  user: User | null;
  activeOrgId: string | null;
  isReady: boolean;
  setSession: (token: string, user: User) => void;
  setActiveOrgId: (orgId: string) => void;
  signOut: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const [token, setToken] = useState<string | null>(null);
  const [user, setUser] = useState<User | null>(null);
  const [activeOrgId, setActiveOrgIdState] = useState<string | null>(null);
  const [isReady, setIsReady] = useState(false);

  useEffect(() => {
    setToken(getStoredToken());
    setUser(getStoredUser());
    setActiveOrgIdState(getStoredActiveOrgId());
    setIsReady(true);
  }, []);

  const setSession = useCallback((nextToken: string, nextUser: User) => {
    setStoredToken(nextToken);
    setStoredUser(nextUser);
    setToken(nextToken);
    setUser(nextUser);
  }, []);

  const setActiveOrgId = useCallback((orgId: string) => {
    setStoredActiveOrgId(orgId);
    setActiveOrgIdState(orgId);
  }, []);

  const signOut = useCallback(() => {
    clearStoredToken();
    clearStoredUser();
    clearStoredActiveOrgId();
    setToken(null);
    setUser(null);
    setActiveOrgIdState(null);
    router.replace("/sign-in");
  }, [router]);

  const value = useMemo(
    () => ({
      token,
      user,
      activeOrgId,
      isReady,
      setSession,
      setActiveOrgId,
      signOut,
    }),
    [token, user, activeOrgId, isReady, setSession, setActiveOrgId, signOut],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return context;
}
