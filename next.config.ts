import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  async redirects() {
    return [
      { source: "/login", destination: "/entrar", permanent: false },
      { source: "/cadastro", destination: "/entrar?modo=cadastro", permanent: false },
      { source: "/registrar", destination: "/entrar?modo=cadastro", permanent: false },
      { source: "/apps", destination: "/loja", permanent: false },
    ];
  },
  // Evita que o TypeScript da pasta de testes entre no build da Vercel.
  typescript: {
    ignoreBuildErrors: false,
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
