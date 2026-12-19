'use client';

import Link from 'next/link';
import { useEffect } from 'react';
import { captureWebException } from '@/lib/monitoring';

export default function AppError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useEffect(() => {
    captureWebException(error, {
      tags: { boundary: 'app-error' },
      extra: error.digest ? { digest: error.digest } : undefined,
    });
  }, [error]);

  return (
    <div className="min-h-[65vh] flex flex-col items-center justify-center px-6 py-16 text-center bg-[#060B18] text-white">
      <div className="max-w-md space-y-4">
        <p className="text-xs font-semibold uppercase tracking-widest text-amber-400">
          Unexpected Error
        </p>
        <h1 className="text-2xl font-bold tracking-tight">Something went wrong</h1>
        <p className="text-sm text-slate-400">
          We ran into an unexpected problem loading this page. The error has been reported.
        </p>
        <div className="flex items-center justify-center gap-3 pt-2">
          <button
            type="button"
            onClick={() => reset()}
            className="rounded-lg bg-amber-500 px-5 py-2.5 text-sm font-semibold text-black hover:bg-amber-400 transition"
          >
            Try again
          </button>
          <Link
            href="/"
            className="rounded-lg border border-slate-700 px-5 py-2.5 text-sm font-medium text-slate-200 hover:bg-slate-800 transition"
          >
            Back to Home
          </Link>
        </div>
      </div>
    </div>
  );
}
