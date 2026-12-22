import React from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Database, Mail, ArrowRight, ArrowLeft } from 'lucide-react';
import { useNotification } from '../context/NotificationContext';

const forgotSchema = z.object({
  email: z.string().email('Please enter a valid work email address'),
});

type ForgotFormData = z.infer<typeof forgotSchema>;

export const ForgotPassword: React.FC = () => {
  const { showToast } = useNotification();
  const navigate = useNavigate();

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<ForgotFormData>({
    resolver: zodResolver(forgotSchema),
  });

  const onSubmit = async (data: ForgotFormData) => {
    try {
      await new Promise((res) => setTimeout(res, 800));
      showToast('Reset Link Sent', `Password reset instructions sent to ${data.email}.`, 'success');
      navigate('/login');
    } catch {
      showToast('Error', 'Unable to initiate password reset.', 'error');
    }
  };

  return (
    <div className="min-h-screen bg-background flex flex-col justify-center items-center p-4">
      <div className="w-full max-w-md space-y-8 bg-white p-8 rounded-3xl border border-outline-variant shadow-lg animate-in fade-in duration-200">
        <div className="text-center space-y-2">
          <div className="w-12 h-12 bg-primary rounded-2xl flex items-center justify-center text-white mx-auto shadow-md">
            <Database className="w-6 h-6 fill-current" />
          </div>
          <h2 className="text-2xl font-extrabold text-on-surface">Forgot Password</h2>
          <p className="text-xs text-secondary">Enter your work email address to receive password reset instructions.</p>
        </div>

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
          <div className="space-y-1">
            <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Work Email</label>
            <div className="relative">
              <Mail className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-outline" />
              <input
                type="email"
                {...register('email')}
                placeholder="you@maxads.com"
                className="w-full bg-surface-container-low border border-outline-variant rounded-xl pl-9 pr-4 py-3 text-xs outline-none focus:ring-2 focus:ring-primary/20 font-medium"
              />
            </div>
            {errors.email && <p className="text-xs text-rose-600 font-semibold">{errors.email.message}</p>}
          </div>

          <button
            type="submit"
            disabled={isSubmitting}
            className="w-full bg-primary text-white font-bold text-xs py-3.5 rounded-xl hover:bg-primary-container transition-all shadow-md flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50"
          >
            {isSubmitting ? 'Sending instructions...' : 'Send Reset Link'}
            <ArrowRight className="w-4 h-4" />
          </button>
        </form>

        <div className="pt-4 border-t border-slate-100 text-center">
          <Link to="/login" className="inline-flex items-center gap-1.5 text-xs font-bold text-primary hover:underline">
            <ArrowLeft className="w-3.5 h-3.5" /> Back to Sign In
          </Link>
        </div>
      </div>
    </div>
  );
};
