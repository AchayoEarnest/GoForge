import type { Metadata } from "next";
import { Footer } from "@/components/footer";
import { Nav } from "@/components/nav";
import "./globals.css";

export const metadata: Metadata = { title: "GoForge Academy", description: "Learn. Code. Debug. Build. Compete." };

// Applies the saved theme (or the device preference) before first paint.
const theme = `try{var t=localStorage.getItem("theme");if(!t)t=matchMedia("(prefers-color-scheme: dark)").matches?"dark":"light";document.documentElement.dataset.theme=t}catch(e){document.documentElement.dataset.theme="light"}`;

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body className="flex min-h-dvh flex-col">
        <script dangerouslySetInnerHTML={{ __html: theme }} />
        <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-2 focus:z-50 focus:rounded-lg focus:bg-surface focus:px-3 focus:py-2">Skip to content</a>
        <Nav />
        <main id="main" className="mx-auto w-full max-w-none flex-1 px-4 py-6 sm:px-6 lg:px-10 2xl:px-16 lg:py-10">{children}</main>
        <Footer />
      </body>
    </html>
  );
}
