"use client";

import React, { useCallback, useState, useRef } from "react";
import { useDropzone } from "react-dropzone";
import { Button } from "@/components/ui/button";
import { cn, convertFileToUrl, getFileType } from "@/lib/utils";
import Image from "next/image";
import Thumbnail from "@/components/Thumbnail";
import { MAX_FILE_SIZE } from "@/constants";
import { useToast } from "@/hooks/use-toast";
import { usePathname, useRouter } from "next/navigation";

interface Props {
  className?: string;
}

type UploadStatus = "pending" | "uploading" | "paused" | "completed" | "error";

interface Transfer {
  id: string; // The UI-generated ID
  fileId?: string; // The backend file ID
  file: File;
  progress: number;
  status: UploadStatus;
  uploadedChunks: Set<number>;
  totalChunks: number;
  speed: number;
}

const CHUNK_SIZE = 5 * 1024 * 1024; // 5MB

const FileUploader = ({ className }: Props) => {
  const path = usePathname();
  const router = useRouter();
  const { toast } = useToast();
  const [transfers, setTransfers] = useState<Transfer[]>([]);
  
  // Keep abort controllers for pausing
  const abortControllers = useRef<Map<string, AbortController>>(new Map());
  const speedIntervals = useRef<Map<string, NodeJS.Timeout>>(new Map());

  const onDrop = useCallback(
    async (acceptedFiles: File[]) => {
      const newTransfers: Transfer[] = [];

      for (const file of acceptedFiles) {
        if (file.size > MAX_FILE_SIZE) {
          toast({
            description: (
              <p className="body-2 text-white">
                <span className="font-semibold">{file.name}</span> is too large.
                Max file size is 5GB.
              </p>
            ),
            className: "error-toast",
          });
          continue;
        }

        const transferId = Math.random().toString(36).substr(2, 9);
        newTransfers.push({
          id: transferId,
          file,
          progress: 0,
          status: "pending",
          uploadedChunks: new Set(),
          totalChunks: Math.ceil(file.size / CHUNK_SIZE),
          speed: 0,
        });
      }

      setTransfers((prev) => [...prev, ...newTransfers]);

      // Automatically start uploads
      for (const transfer of newTransfers) {
        startUpload(transfer.id, transfer);
      }
    },
    [toast],
  );

  const startUpload = async (id: string, initialTransfer?: Transfer) => {
    setTransfers((prev) =>
      prev.map((t) => (t.id === id ? { ...t, status: "uploading" } : t))
    );

    let t = initialTransfer || transfers.find((x) => x.id === id);
    if (!t) return;

    let fileId = t.fileId;

    // 1. Init upload if not done yet
    if (!fileId) {
      try {
        const res = await fetch("/api/go/files/upload/init", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            name: t.file.name,
            size: t.file.size,
            mime_type: t.file.type || "application/octet-stream",
          }),
        });
        
        if (!res.ok) throw new Error("Failed to initialize upload");
        const data = await res.json();
        fileId = data.file_id;
        
        setTransfers((prev) =>
          prev.map((tr) => (tr.id === id ? { ...tr, fileId } : tr))
        );
      } catch (err) {
        console.error(err);
        setTransfers((prev) =>
          prev.map((tr) => (tr.id === id ? { ...tr, status: "error" } : tr))
        );
        return;
      }
    }

    // 2. Upload chunks
    const abortController = new AbortController();
    abortControllers.current.set(id, abortController);
    
    // Speed tracking variables
    let bytesUploadedSinceLastTick = 0;
    const interval = setInterval(() => {
      setTransfers((prev) =>
        prev.map((tr) =>
          tr.id === id ? { ...tr, speed: bytesUploadedSinceLastTick } : tr
        )
      );
      bytesUploadedSinceLastTick = 0;
    }, 1000);
    speedIntervals.current.set(id, interval);

    try {
      for (let i = 0; i < t.totalChunks; i++) {
        if (abortController.signal.aborted) break;

        // Ensure we get latest state in case of concurrent updates (like pause)
        // Actually, we trust the abortController to stop us.
        let currentT = t; // we need latest chunks, but for simplicity we rely on local set
        // A better approach is reading from a ref, but local is ok since we only add.
        
        // Wait, to support resume properly, we need the latest set
        setTransfers(prev => {
          const latest = prev.find(tr => tr.id === id);
          if (latest) currentT = latest;
          return prev;
        });

        if (currentT.uploadedChunks.has(i)) continue;

        const start = i * CHUNK_SIZE;
        const end = Math.min(start + CHUNK_SIZE, t.file.size);
        const chunk = t.file.slice(start, end);
        
        let success = false;
        let retries = 0;
        
        while (!success && retries < 3) {
          if (abortController.signal.aborted) break;
          
          try {
            const formData = new FormData();
            formData.append("chunkIndex", i.toString());
            formData.append("chunk", chunk);

            const chunkRes = await fetch(`/api/go/files/upload/${fileId}/chunk`, {
              method: "POST",
              body: formData,
              signal: abortController.signal,
            });

            if (!chunkRes.ok) throw new Error(`Chunk upload failed with status ${chunkRes.status}`);
            
            success = true;
          } catch (e: any) {
            if (e.name === "AbortError") throw e;
            console.warn(`Chunk ${i} failed, retrying... (${retries + 1}/3)`);
            retries++;
            if (retries >= 3) throw e;
            // Wait 2 seconds before retry to allow Nginx to route to healthy node
            await new Promise(resolve => setTimeout(resolve, 2000));
          }
        }

        bytesUploadedSinceLastTick += chunk.size;
        
        setTransfers((prev) =>
          prev.map((tr) => {
            if (tr.id === id) {
              const newChunks = new Set(tr.uploadedChunks);
              newChunks.add(i);
              return {
                ...tr,
                uploadedChunks: newChunks,
                progress: Math.round((newChunks.size / tr.totalChunks) * 100),
              };
            }
            return tr;
          })
        );
      }

      if (abortController.signal.aborted) {
        return; // Stopped by user
      }

      // 3. Complete Upload
      const completeRes = await fetch(`/api/go/files/upload/${fileId}/complete`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ total_chunks: t.totalChunks }),
      });

      if (!completeRes.ok) throw new Error("Completion failed");

      setTransfers((prev) =>
        prev.map((tr) => (tr.id === id ? { ...tr, status: "completed", progress: 100 } : tr))
      );
      
      // Refresh the server component to show the new file
      router.refresh();

    } catch (err: any) {
      if (err.name === "AbortError") {
        console.log("Upload paused");
      } else {
        console.error(err);
        setTransfers((prev) =>
          prev.map((tr) => (tr.id === id ? { ...tr, status: "error" } : tr))
        );
      }
    } finally {
      abortControllers.current.delete(id);
      clearInterval(speedIntervals.current.get(id));
      speedIntervals.current.delete(id);
    }
  };

  const pauseUpload = (id: string) => {
    const controller = abortControllers.current.get(id);
    if (controller) {
      controller.abort();
    }
    setTransfers((prev) =>
      prev.map((tr) => (tr.id === id ? { ...tr, status: "paused", speed: 0 } : tr))
    );
  };

  const resumeUpload = (id: string) => {
    startUpload(id);
  };

  const { getRootProps, getInputProps } = useDropzone({ onDrop });

  const handleRemoveFile = (e: React.MouseEvent, id: string) => {
    e.stopPropagation();
    pauseUpload(id); // abort if running
    setTransfers((prev) => prev.filter((t) => t.id !== id));
  };

  const formatSpeed = (bytesPerSec: number) => {
    if (bytesPerSec === 0) return "0 B/s";
    const mb = bytesPerSec / (1024 * 1024);
    if (mb >= 1) return `${mb.toFixed(1)} MB/s`;
    const kb = bytesPerSec / 1024;
    return `${kb.toFixed(1)} KB/s`;
  };

  return (
    <div {...getRootProps()} className="cursor-pointer">
      <input {...getInputProps()} />
      <Button type="button" className={cn("uploader-button", className)}>
        <Image
          src="/assets/icons/upload.svg"
          alt="upload"
          width={24}
          height={24}
        />{" "}
        <p>Upload</p>
      </Button>
      {transfers.length > 0 && (
        <ul className="uploader-preview-list">
          <h4 className="h4 text-light-100">Transfers</h4>

          {transfers.map((t) => {
            const { type, extension } = getFileType(t.file.name);

            return (
              <li key={t.id} className="uploader-preview-item flex-col items-start gap-2">
                <div className="flex items-center gap-3 w-full justify-between">
                  <div className="flex items-center gap-3">
                    <Thumbnail
                      type={type}
                      extension={extension}
                      url={convertFileToUrl(t.file)}
                    />
                    <div className="preview-item-name flex flex-col">
                      <span>{t.file.name}</span>
                      <span className="text-xs text-light-200">
                        {t.status === "uploading" && `${t.progress}% • ${formatSpeed(t.speed)}`}
                        {t.status === "paused" && "Paused"}
                        {t.status === "completed" && "Completed - Processing Checksum"}
                        {t.status === "error" && "Error"}
                        {t.status === "pending" && "Pending..."}
                      </span>
                    </div>
                  </div>
                  
                  <div className="flex gap-2 items-center" onClick={(e) => e.stopPropagation()}>
                    {t.status === "uploading" && (
                      <button onClick={() => pauseUpload(t.id)} className="p-1 hover:bg-light-300 rounded">
                        <Image src="/assets/icons/play.svg" width={20} height={20} alt="Pause" className="rotate-90" />
                        {/* Note: I reused an icon and rotated it for pause, or we can just use text. Let's use text for robustness */}
                        <span className="text-xs font-bold text-brand">PAUSE</span>
                      </button>
                    )}
                    {(t.status === "paused" || t.status === "error") && (
                      <button onClick={() => resumeUpload(t.id)} className="p-1 hover:bg-light-300 rounded">
                        <span className="text-xs font-bold text-brand">RESUME</span>
                      </button>
                    )}
                    <button onClick={(e) => handleRemoveFile(e, t.id)} className="p-1 hover:bg-light-300 rounded">
                      <Image src="/assets/icons/remove.svg" width={24} height={24} alt="Remove" />
                    </button>
                  </div>
                </div>

                {/* Progress Bar & Animation */}
                <div className="w-full bg-light-300 h-2 rounded-full overflow-hidden relative mt-1">
                  <div 
                    className={cn(
                      "h-full rounded-full transition-all duration-300", 
                      t.status === "error" ? "bg-red" : "bg-brand"
                    )}
                    style={{ width: `${t.progress}%` }}
                  />
                  {t.status === "uploading" && (
                    <div className="absolute top-0 left-0 h-full w-full opacity-30 animate-pulse bg-gradient-to-r from-transparent via-white to-transparent" 
                         style={{ backgroundSize: "200% 100%", animation: "shimmer 1.5s infinite linear" }} 
                    />
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}
      
      <style dangerouslySetInnerHTML={{__html: `
        @keyframes shimmer {
          0% { background-position: -200% 0; }
          100% { background-position: 200% 0; }
        }
      `}} />
    </div>
  );
};

export default FileUploader;
