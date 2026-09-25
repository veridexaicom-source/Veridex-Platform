import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Field } from '../ui';

function AuthCard({ title, subtitle, children, footer }: { title: string; subtitle: string; children: React.ReactNode; footer?: React.ReactNode }) {
  return <div className="auth-wrap"><section className="panel auth-card">
    <span className="eyebrow">Veridex identity</span>
    <h2>{title}</h2>
    <p className="auth-sub">{subtitle}</p>
    {children}
    {footer && <footer className="auth-foot">{footer}</footer>}
  </section></div>;
}

export function LoginPage() {
  const navigate = useNavigate();
  const [step, setStep] = useState<'password' | 'mfa'>('password');
  return <AuthCard title="Sign in" subtitle="Use your work account. SSO is enforced for this tenant."
    footer={<><Link to="/forgot-password">Forgot password?</Link><Link to="/invite">Have an invitation?</Link></>}>
    {step === 'password' ? <form className="form" onSubmit={(event) => { event.preventDefault(); setStep('mfa'); }}>
      <button type="button" className="btn sso" onClick={() => navigate('/select-tenant')}>Continue with Microsoft Entra ID</button>
      <div className="divider"><span>or with email</span></div>
      <Field label="Email" type="email" value="amara@acme-demo.io" />
      <Field label="Password" type="password" value="correct horse battery" />
      <button className="btn primary" type="submit">Continue</button>
    </form> : <form className="form" onSubmit={(event) => { event.preventDefault(); navigate('/select-tenant'); }}>
      <p className="mfa-hint">Enter the 6-digit code from your authenticator app.</p>
      <div className="mfa-boxes">{[4, 8, 2, null, null, null].map((digit, index) => <span key={index} className={digit === null ? 'mfa-box' : 'mfa-box filled'}>{digit ?? ''}</span>)}</div>
      <button className="btn primary" type="submit">Verify and sign in</button>
      <button type="button" className="btn" onClick={() => setStep('password')}>Back</button>
    </form>}
  </AuthCard>;
}

export function LogoutPage() {
  return <AuthCard title="Signed out" subtitle="Your session and all device tokens for this browser have been revoked.">
    <ul className="plain-list">
      <li><strong>Session</strong><span>Revoked server-side</span></li>
      <li><strong>Refresh token</strong><span>Rotated and invalidated</span></li>
      <li><strong>Audit</strong><span>Sign-out event recorded</span></li>
    </ul>
    <Link className="btn primary" to="/login">Sign back in</Link>
  </AuthCard>;
}

export function ForgotPasswordPage() {
  const [sent, setSent] = useState(false);
  return <AuthCard title="Reset your password" subtitle="We will email you a time-limited reset link.">
    {sent ? <><p className="success-note">If an account exists for <strong>amara@acme-demo.io</strong>, a reset link is on its way. It expires in 30 minutes.</p><Link className="btn" to="/login">Back to sign in</Link></>
      : <form className="form" onSubmit={(event) => { event.preventDefault(); setSent(true); }}>
        <Field label="Email" type="email" value="amara@acme-demo.io" />
        <button className="btn primary" type="submit">Send reset link</button>
      </form>}
  </AuthCard>;
}

export function ResetPasswordPage() {
  const [done, setDone] = useState(false);
  return <AuthCard title="Choose a new password" subtitle="Reset link verified. Your other sessions will be revoked.">
    {done ? <><p className="success-note">Password updated. All other sessions were revoked.</p><Link className="btn primary" to="/login">Sign in</Link></>
      : <form className="form" onSubmit={(event) => { event.preventDefault(); setDone(true); }}>
        <Field label="New password" type="password" value="correct horse battery" />
        <ul className="pw-rules"><li className="pass">At least 12 characters</li><li className="pass">Not a previously used password</li><li className="pass">Passes breach screening</li></ul>
        <Field label="Confirm new password" type="password" value="correct horse battery" />
        <button className="btn primary" type="submit">Update password</button>
      </form>}
  </AuthCard>;
}

export function InvitePage() {
  const [accepted, setAccepted] = useState(false);
  return <AuthCard title="You're invited" subtitle="Sofia Lindqvist has been invited to join Acme Demo Corp as a Reviewer.">
    {accepted ? <><p className="success-note">Welcome aboard. Your account is ready.</p><Link className="btn primary" to="/app/documents">Enter workspace</Link></>
      : <>
        <ul className="plain-list">
          <li><strong>Workspace</strong><span>Acme Demo Corp</span></li>
          <li><strong>Role</strong><span>Reviewer — decide review gates, annotate</span></li>
          <li><strong>Invited by</strong><span>Amara Osei · 2 days ago</span></li>
          <li><strong>Expires</strong><span>in 5 days</span></li>
        </ul>
        <form className="form" onSubmit={(event) => { event.preventDefault(); setAccepted(true); }}>
          <Field label="Full name" value="Sofia Lindqvist" />
          <Field label="Set a password" type="password" value="correct horse battery" />
          <button className="btn primary" type="submit">Accept invitation</button>
        </form>
      </>}
  </AuthCard>;
}

export function SelectTenantPage() {
  const tenants = [
    { name: 'Acme Demo Corp', role: 'Tenant admin', href: '/app/documents', note: 'Last active 12 min ago' },
    { name: 'Northwind Traders', role: 'Reviewer', href: '/review', note: '3 items in your queue' },
  ];
  return <AuthCard title="Choose a workspace" subtitle="Your identity is member of two tenants.">
    <div className="tenant-pick">{tenants.map((tenant) => <Link key={tenant.name} className="tenant-card" to={tenant.href}><strong>{tenant.name}</strong><span>{tenant.role}</span><small>{tenant.note}</small></Link>)}</div>
    <Link className="btn" to="/platform-admin">Platform administration →</Link>
  </AuthCard>;
}
