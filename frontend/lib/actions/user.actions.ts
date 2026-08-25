"use server";

import { redirect } from "next/navigation";
import { cookies } from "next/headers";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081/api";

const handleError = (error: unknown, message: string) => {
  console.error(message, error);
  throw error;
};

export const createAccount = async ({
  email,
  password,
}: {
  email: string;
  password?: string;
}) => {
  try {
    const res = await fetch(`${API_BASE_URL}/auth/register`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ email, password }),
    });

    if (!res.ok) {
      const err = await res.json();
      throw new Error(err.error || "Failed to create account");
    }

    const data = await res.json();
    return data;
  } catch (error) {
    handleError(error, "Failed to create account");
  }
};

export const signInUser = async ({
  email,
  password,
}: {
  email: string;
  password?: string;
}) => {
  try {
    const res = await fetch(`${API_BASE_URL}/auth/login`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ email, password }),
    });

    if (!res.ok) {
      const err = await res.json();
      throw new Error(err.error || "Failed to sign in");
    }


    // Set cookie from response headers if possible, or parse standard response.
    // In our Go backend, it sets the cookie 'auth_token' directly.
    // However, since this is a server action calling a backend API, we need to proxy the set-cookie header.
    const setCookieHeader = res.headers.get("set-cookie");
    if (setCookieHeader) {
      // Very basic parsing for development. In production, use a proper cookie parser
      const match = setCookieHeader.match(/auth_token=([^;]+)/);
      if (match) {
        (await cookies()).set("auth_token", match[1], {
          path: "/",
          httpOnly: true,
          sameSite: "strict",
          secure: process.env.NODE_ENV === "production",
        });
      }
    }

    return { status: "success" };
  } catch (error) {
    handleError(error, "Failed to sign in user");
  }
};

export const signOutUser = async () => {
  try {
    (await cookies()).delete("auth_token");
  } catch (error) {
    handleError(error, "Failed to sign out user");
  } finally {
    redirect("/sign-in");
  }
};

export const getCurrentUser = async () => {
  try {
    const cookieStore = await cookies();
    const token = cookieStore.get("auth_token");
    if (!token) return null;

    // Call /api/me (we need to implement this in Go backend, which we did partially)
    const res = await fetch(`${API_BASE_URL}/me`, {
      headers: {
        Cookie: `auth_token=${token.value}`,
      },
    });

    if (!res.ok) return null;

    const user = await res.json();
    return user;
  } catch (error) {
    console.log(error);
    return null;
  }
};

export const verifySecret = async (args: any) => 'session-id';
export const sendEmailOTP = async (args: any) => 'account-id';
