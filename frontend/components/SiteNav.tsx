"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

interface NavLink {
  href: string;
  label: string;
  matchPrefix?: string;
}

const LINKS: ReadonlyArray<NavLink> = [
  { href: "/", label: "Catalog", matchPrefix: "/apis" },
  { href: "/new", label: "New API" },
  { href: "/upload", label: "Upload Spec" },
];

function isActive(pathname: string, link: NavLink): boolean {
  if (pathname === link.href) return true;
  if (link.href === "/" && pathname === "/") return true;
  if (link.matchPrefix && pathname.startsWith(link.matchPrefix)) return true;
  return false;
}

export function SiteNav() {
  const pathname = usePathname();
  return (
    <header className="border-b border-slate-200 bg-white">
      <nav className="max-w-5xl mx-auto px-6 h-14 flex items-center justify-between">
        <Link
          href="/"
          className="font-mono text-sm tracking-tight text-slate-900 hover:text-blue-600"
        >
          goose-org<span className="text-slate-400">/api-catalogue</span>
        </Link>
        <ul className="flex items-center gap-1 text-sm">
          {LINKS.map((link) => {
            const active = isActive(pathname, link);
            return (
              <li key={link.href}>
                <Link
                  href={link.href}
                  aria-current={active ? "page" : undefined}
                  className={
                    active
                      ? "px-3 py-1.5 rounded-md bg-slate-100 text-slate-900 font-medium"
                      : "px-3 py-1.5 rounded-md text-slate-600 hover:text-slate-900 hover:bg-slate-50"
                  }
                >
                  {link.label}
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>
    </header>
  );
}
