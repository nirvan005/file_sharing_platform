import React from "react";
import Sidebar from "@/components/Sidebar";
import MobileNavigation from "@/components/MobileNavigation";
import Header from "@/components/Header";
import { getCurrentUser } from "@/lib/actions/user.actions";
import { redirect } from "next/navigation";
import { Toaster } from "@/components/ui/toaster";

export const dynamic = "force-dynamic";

const Layout = async ({ children }: { children: React.ReactNode }) => {
  const currentUser = await getCurrentUser();

  if (!currentUser) return redirect("/sign-in");

  return (
    <main className="flex h-screen">
      <Sidebar fullName={currentUser.email.split('@')[0]} email={currentUser.email} avatar={`https://api.dicebear.com/7.x/initials/svg?seed=${currentUser.email}`} />

      <section className="flex h-full flex-1 flex-col">
        <MobileNavigation fullName={currentUser.email.split('@')[0]} email={currentUser.email} avatar={`https://api.dicebear.com/7.x/initials/svg?seed=${currentUser.email}`} />
        <Header userId={currentUser.id} accountId={currentUser.id} />
        <div className="main-content">{children}</div>
      </section>

      <Toaster />
    </main>
  );
};
export default Layout;
