'use client';

import { FormEvent, useState } from 'react';
import Link from 'next/link';

export default function AdminLoginPage() {
  const [email,setEmail]=useState(''); const [password,setPassword]=useState(''); const [totp,setTotp]=useState(''); const [error,setError]=useState(''); const [busy,setBusy]=useState(false);
  async function submit(event: FormEvent) {
    event.preventDefault(); setBusy(true); setError('');
    try { const response=await fetch('/api/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({email,password,totp})}); const data=await response.json().catch(()=>({})); if(!response.ok) throw new Error(data.error||'登录失败'); window.location.href='/admin'; }
    catch (reason) { setError(reason instanceof Error ? reason.message : '登录失败'); setBusy(false); }
  }
  return <main className="login-page"><section className="login-card"><Link className="brand" href="/"><span className="brand-mark">旁</span><span>旁枝</span></Link><p className="kicker">PRIVATE WRITING ROOM</p><h1>管理员登录</h1><p>前台始终公开，只有内容管理需要身份验证。</p><form onSubmit={submit}><label>邮箱<input type="email" autoComplete="username" required value={email} onChange={(e)=>setEmail(e.target.value)} /></label><label>密码<input type="password" autoComplete="current-password" required value={password} onChange={(e)=>setPassword(e.target.value)} /></label><label>验证器代码 <small>未启用可留空</small><input inputMode="numeric" autoComplete="one-time-code" maxLength={6} value={totp} onChange={(e)=>setTotp(e.target.value.replace(/\D/g,''))} /></label>{error&&<div className="form-error">{error}</div>}<button disabled={busy}>{busy?'正在验证…':'进入工作台'}</button></form><Link className="login-back" href="/">← 返回公开网站</Link></section></main>;
}
