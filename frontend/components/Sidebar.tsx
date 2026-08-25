"use client";

import Link from "next/link";
import Image from "next/image";
import { navItems } from "@/constants";
import { usePathname } from "next/navigation";
import { cn, convertFileSize } from "@/lib/utils";
import React, { useState, useEffect } from "react";

interface Props {
  fullName: string;
  avatar: string;
  email: string;
}

const PerformanceMetrics = () => {
  const [metrics, setMetrics] = useState<any>(null);

  useEffect(() => {
    const fetchMetrics = async () => {
      try {
        const res = await fetch("/api/go/system/status");
        if (res.ok) {
          const data = await res.json();
          setMetrics(data);
        }
      } catch (err) {
        console.error("Failed to fetch metrics", err);
      }
    };

    fetchMetrics();
    const interval = setInterval(fetchMetrics, 2000);
    return () => clearInterval(interval);
  }, []);

  if (!metrics) return null;

  return (
    <div className="hidden lg:flex flex-col gap-2 p-4 bg-light-300 rounded-xl mt-auto mx-4 mb-4 text-brand">
      <h4 className="text-sm font-bold border-b border-light-200 pb-1">System Metrics</h4>
      <div className="text-xs space-y-1">
        <p><strong>Node:</strong> <span className="text-light-100">{metrics.server_id}</span></p>
        <p><strong>Active Transfers:</strong> <span className="text-light-100">{metrics.active_transfers}</span></p>
        <p><strong>Files Available:</strong> <span className="text-light-100">{metrics.completed_transfers}</span></p>
        <p><strong>Total Data:</strong> <span className="text-light-100">{convertFileSize(metrics.total_bytes_transferred)}</span></p>
      </div>
    </div>
  );
};


const Sidebar = ({ fullName, avatar, email }: Props) => {
  const pathname = usePathname();

  return (
    <aside className="sidebar">
      <Link href="/">
        <Image
          src="/assets/icons/logo-full-brand.svg"
          alt="logo"
          width={160}
          height={50}
          className="hidden h-auto lg:block"
        />

        <Image
          src="/assets/icons/logo-brand.svg"
          alt="logo"
          width={52}
          height={52}
          className="lg:hidden"
        />
      </Link>

      <nav className="sidebar-nav">
        <ul className="flex flex-1 flex-col gap-6">
          {navItems.map(({ url, name, icon }) => (
            <Link key={name} href={url} className="lg:w-full">
              <li
                className={cn(
                  "sidebar-nav-item",
                  pathname === url && "shad-active",
                )}
              >
                <Image
                  src={icon}
                  alt={name}
                  width={24}
                  height={24}
                  className={cn(
                    "nav-icon",
                    pathname === url && "nav-icon-active",
                  )}
                />
                <p className="hidden lg:block">{name}</p>
              </li>
            </Link>
          ))}
        </ul>
      </nav>

      <PerformanceMetrics />

      <div className="sidebar-user-info mt-auto">
        <Image
          src={avatar}
          alt="Avatar"
          width={44}
          height={44}
          className="sidebar-user-avatar"
        />
        <div className="hidden lg:block">
          <p className="subtitle-2 capitalize">{fullName}</p>
          <p className="caption">{email}</p>
        </div>
      </div>
    </aside>
  );
};
export default Sidebar;
