import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  eslint: {
    ignoreDuringBuilds: true,
  },
  images: {
    remotePatterns: [
      {
        protocol: "https",
        hostname: "api.dicebear.com",
      },
    ],
  },
  async rewrites() {
    const destinationUrl = process.env.PROXY_API_URL || 'http://localhost:8081/api';
    return [
      {
        source: '/api/go/:path*',
        destination: `${destinationUrl}/:path*`,
      },
    ]
  },
};

export default nextConfig;
