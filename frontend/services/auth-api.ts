import { apiRequest } from "@/services/api-client";
import type { AuthResponse, SignInRequest, SignUpRequest } from "@/types/api";

export function signUp(payload: SignUpRequest) {
  return apiRequest<AuthResponse>("/auth/signup", {
    method: "POST",
    body: payload,
  });
}

export function signIn(payload: SignInRequest) {
  return apiRequest<AuthResponse>("/auth/signin", {
    method: "POST",
    body: payload,
  });
}
