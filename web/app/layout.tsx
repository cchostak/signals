import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "./globals.css";

const inter = Inter({
  subsets: ["latin"],
  variable: "--font-inter",
  display: "swap",
});

export const metadata: Metadata = {
  title: {
    default: "SignalRoom — Incident Coordination",
    template: "%s | SignalRoom",
  },
  description:
    "Real-time incident coordination for small ops teams. Live timelines, responder rooms, and automated postmortems without enterprise overhead.",
  keywords: ["incident management", "on-call", "status page", "ops", "devops"],
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" className={inter.variable}>
      <head>
        <link rel="preconnect" href="https://fonts.googleapis.com" />
      </head>
      <body>{children}</body>
    </html>
  );
}
