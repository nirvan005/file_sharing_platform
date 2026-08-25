"use server";

import { cookies } from "next/headers";
import { getFileType } from "@/lib/utils";
import { revalidatePath } from "next/cache";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8081/api";

const getAuthToken = async () => {
  const cookieStore = await cookies();
  const token = cookieStore.get("auth_token");
  return token?.value;
};

export const getFiles = async (args?: any) => {
  try {
    const token = await getAuthToken();
    if (!token) return { documents: [], total: 0 };

    const { types, searchText, sort } = args || {};

    const isShared = types && types.includes("shared");
    const endpoint = isShared ? "/files/shared" : "/files";

    const res = await fetch(`${API_BASE_URL}${endpoint}`, {
      headers: {
        Cookie: `auth_token=${token}`,
      },
      cache: 'no-store'
    });

    if (!res.ok) throw new Error("Failed to fetch files");
    const data = await res.json();
    
    // Map backend files to frontend Appwrite-like shape
    let documents = (data.files || []).map((f: any) => {
      const extension = f.name.split('.').pop() || '';
      const type = getFileType(f.name).type;
      
      return {
        $id: f.id,
        name: f.name,
        size: f.size,
        type: type,
        extension: extension,
        url: `/api/go/files/${f.id}/download`,
        accountId: f.owner_id,
        ownerEmail: f.owner_email || f.owner_id || "Unknown",
        owner: f.owner_email ? { fullName: f.owner_email.split("@")[0] } : undefined,
        $createdAt: f.created_at,
        $updatedAt: f.updated_at,
        status: f.status,
      };
    });

    if (types && types.length > 0 && !isShared) {
      documents = documents.filter((doc: any) => types.includes(doc.type));
    }

    return { documents, total: documents.length };
  } catch (error) {
    console.error(error);
    return { documents: [], total: 0 };
  }
};

export const uploadFile = async (args?: any) => ({});

export const deleteFile = async ({ fileId, path }: { fileId: string; path: string }) => {
  try {
    const token = await getAuthToken();
    if (!token) return false;

    const res = await fetch(`${API_BASE_URL}/files/${fileId}`, {
      method: 'DELETE',
      headers: {
        Cookie: `auth_token=${token}`,
      },
    });

    if (!res.ok) throw new Error("Failed to delete file");
    
    // Revalidate so the file list refreshes
    revalidatePath(path);
    revalidatePath("/");
    return true;
  } catch (error) {
    console.error(error);
    return false;
  }
};

export const renameFile = async ({ fileId, name, extension, path }: { fileId: string; name: string; extension: string; path: string }) => {
  try {
    const token = await getAuthToken();
    if (!token) return false;

    const res = await fetch(`${API_BASE_URL}/files/${fileId}/rename`, {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json',
        Cookie: `auth_token=${token}`,
      },
      body: JSON.stringify({ name }),
    });

    if (!res.ok) throw new Error("Failed to rename file");
    revalidatePath(path);
    revalidatePath("/");
    return true;
  } catch (error) {
    console.error(error);
    return false;
  }
};

export const updateFileUsers = async ({ fileId, emails, path }: { fileId: string; emails: string[]; path: string }) => {
  try {
    const token = await getAuthToken();
    if (!token) return false;

    for (const email of emails) {
      const res = await fetch(`${API_BASE_URL}/files/${fileId}/share`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Cookie: `auth_token=${token}`,
        },
        body: JSON.stringify({ email, permission: "READ" })
      });
      if (!res.ok) throw new Error(`Failed to share with ${email}`);
    }
    revalidatePath(path);
    revalidatePath("/");
    return true;
  } catch (error) {
    console.error(error);
    return false;
  }
};

export const getTotalSpaceUsed = async () => {
  try {
    const token = await getAuthToken();
    if (!token) return emptySpace();

    const res = await fetch(`${API_BASE_URL}/files`, {
      headers: { Cookie: `auth_token=${token}` },
      cache: 'no-store'
    });
    if (!res.ok) return emptySpace();

    const data = await res.json();
    const files: any[] = data.files || [];

    const used = files.reduce((sum: number, f: any) => sum + (f.size || 0), 0);

    const byType = (type: string) => {
      const filtered = files.filter((f: any) => getFileType(f.name).type === type);
      const size = filtered.reduce((sum: number, f: any) => sum + (f.size || 0), 0);
      const latestDate = filtered.length > 0 ? filtered[0].created_at : "";
      return { size, latestDate };
    };

    return {
      used,
      document: byType("document"),
      image: byType("image"),
      video: byType("video"),
      audio: byType("audio"),
      other: byType("other"),
    };
  } catch {
    return emptySpace();
  }
};

const emptySpace = () => ({
  used: 0,
  document: { size: 0, latestDate: "" },
  image: { size: 0, latestDate: "" },
  video: { size: 0, latestDate: "" },
  audio: { size: 0, latestDate: "" },
  other: { size: 0, latestDate: "" },
});
