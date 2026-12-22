import React from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Database, Lock, Mail, ArrowRight, ShieldCheck } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { useNotification } from '../context/NotificationContext';

const loginSchema = z.object({
  email: z.string().email('Please enter a valid email address'),
  password: z.string().min(6, 'Password must be at least 6 characters long'),
});

type LoginFormData = z.infer<typeof loginSchema>;

export const Login: React.FC = () => {
  const { login } = useAuth();
  const { showToast } = useNotification();
  const navigate = useNavigate();

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<LoginFormData>({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = async (data: LoginFormData) => {
    try {
      await login(data.email, data.password);
      showToast('Welcome back!', 'Successfully signed in to MaxAds Console.', 'success');
      navigate('/dashboard');
    } catch (err: any) {
      const msg = err?.response?.data?.error || 'Invalid email or password. Please try again.';
      showToast('Authentication Failed', msg, 'error');
    }
  };

  return (
    <div className="min-h-screen bg-background flex flex-col justify-center items-center p-4">
      <div className="w-full max-w-md space-y-8 bg-white p-8 rounded-3xl border border-outline-variant shadow-lg">
        {/* Brand Icon & Header */}
        <div className="text-center space-y-2">
          <div className="w-12 h-12 bg-primary rounded-2xl flex items-center justify-center text-white mx-auto shadow-md">
            <Database className="w-6 h-6 fill-current" />
          </div>
          <h2 className="text-2xl font-extrabold text-on-surface">Sign in to MaxAds</h2>
          <p className="text-xs text-secondary">Access your enterprise ad server and RTB telemetry dashboard.</p>
        </div>

        {/* Form */}
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
          <div className="space-y-1">
            <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Work Email</label>
            <div className="relative">
              <Mail className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-outline" />
              <input
                type="email"
                {...register('email')}
                className="w-full bg-surface-container-low border border-outline-variant rounded-xl pl-9 pr-4 py-3 text-xs outline-none focus:ring-2 focus:ring-primary/20 font-medium"
              />
            </div>
            {errors.email && <p className="text-xs text-rose-600 font-semibold">{errors.email.message}</p>}
          </div>

          <div className="space-y-1">
            <div className="flex justify-between items-center">
              <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Password</label>
              <Link to="/forgot-password" className="text-xs font-bold text-primary hover:underline">Forgot password?</Link>
            </div>
            <div className="relative">
              <Lock className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-outline" />
              <input
                type="password"
                {...register('password')}
                className="w-full bg-surface-container-low border border-outline-variant rounded-xl pl-9 pr-4 py-3 text-xs outline-none focus:ring-2 focus:ring-primary/20 font-medium"
              />
            </div>
            {errors.password && <p className="text-xs text-rose-600 font-semibold">{errors.password.message}</p>}
          </div>

          <button
            type="submit"
            disabled={isSubmitting}
            className="w-full bg-primary text-white font-bold text-xs py-3.5 rounded-xl hover:bg-primary-container transition-all shadow-md flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50"
          >
            {isSubmitting ? 'Signing in...' : 'Sign In to Console'}
            <ArrowRight className="w-4 h-4" />
          </button>
        </form>

        <div className="pt-4 border-t border-slate-100 text-center space-y-3">
          <p className="text-xs text-secondary">
            Don't have an enterprise account?{' '}
            <Link to="/signup" className="font-bold text-primary hover:underline">
              Create account
            </Link>
          </p>
          <div className="inline-flex items-center gap-1.5 text-[10px] text-emerald-700 bg-emerald-50 px-3 py-1 rounded-full border border-emerald-200 font-mono">
            <ShieldCheck className="w-3.5 h-3.5" /> SOC2 Type II Certified Gateway
          </div>
        </div>
      </div>
    </div>
  );
};
