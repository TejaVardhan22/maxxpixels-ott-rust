import React from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Database, Mail, User as UserIcon, Building, ArrowRight, Lock } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { useNotification } from '../context/NotificationContext';

const signupSchema = z.object({
  name: z.string().min(2, 'Full name is required'),
  email: z.string().email('Please enter a valid work email address'),
  organization: z.string().min(2, 'Organization name is required'),
  password: z.string().min(6, 'Password must be at least 6 characters long'),
});

type SignupFormData = z.infer<typeof signupSchema>;

export const Signup: React.FC = () => {
  const { signup } = useAuth();
  const { showToast } = useNotification();
  const navigate = useNavigate();

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<SignupFormData>({
    resolver: zodResolver(signupSchema),
  });

  const onSubmit = async (data: SignupFormData) => {
    try {
      await signup(data.name, data.email, data.organization, data.password);
      showToast('Account Created!', `Welcome to MaxAds Enterprise, ${data.name}.`, 'success');
      navigate('/dashboard');
    } catch (err: any) {
      const msg = err?.response?.data?.error || err?.message || 'Unable to create account. Please try again.';
      showToast('Registration Error', msg, 'error');
    }
  };

  return (
    <div className="min-h-screen bg-background flex flex-col justify-center items-center p-4">
      <div className="w-full max-w-md space-y-8 bg-white p-8 rounded-3xl border border-outline-variant shadow-lg">
        <div className="text-center space-y-2">
          <div className="w-12 h-12 bg-primary rounded-2xl flex items-center justify-center text-white mx-auto shadow-md">
            <Database className="w-6 h-6 fill-current" />
          </div>
          <h2 className="text-2xl font-extrabold text-on-surface">Create MaxAds Account</h2>
          <p className="text-xs text-secondary">Start serving ads with sub-5ms SLA programmatic latency.</p>
        </div>

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <div className="space-y-1">
            <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Full Name</label>
            <div className="relative">
              <UserIcon className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-outline" />
              <input
                type="text"
                {...register('name')}
                className="w-full bg-surface-container-low border border-outline-variant rounded-xl pl-9 pr-4 py-3 text-xs outline-none focus:ring-2 focus:ring-primary/20 font-medium"
              />
            </div>
            {errors.name && <p className="text-xs text-rose-600 font-semibold">{errors.name.message}</p>}
          </div>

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
            <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Organization Name</label>
            <div className="relative">
              <Building className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-outline" />
              <input
                type="text"
                {...register('organization')}
                className="w-full bg-surface-container-low border border-outline-variant rounded-xl pl-9 pr-4 py-3 text-xs outline-none focus:ring-2 focus:ring-primary/20 font-medium"
              />
            </div>
            {errors.organization && <p className="text-xs text-rose-600 font-semibold">{errors.organization.message}</p>}
          </div>

          <div className="space-y-1">
            <label className="text-xs font-bold text-on-surface uppercase tracking-wider">Password</label>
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
            className="w-full bg-primary text-white font-bold text-xs py-3.5 rounded-xl hover:bg-primary-container transition-all shadow-md flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50 mt-2"
          >
            {isSubmitting ? 'Creating Account...' : 'Get Started with MaxAds'}
            <ArrowRight className="w-4 h-4" />
          </button>
        </form>

        <div className="pt-4 border-t border-slate-100 text-center">
          <p className="text-xs text-secondary">
            Already have an account?{' '}
            <Link to="/login" className="font-bold text-primary hover:underline">
              Sign in
            </Link>
          </p>
        </div>
      </div>
    </div>
  );
};
