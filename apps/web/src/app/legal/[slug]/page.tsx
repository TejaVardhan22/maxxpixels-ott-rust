'use client';
import { useEffect,useState } from 'react';
import { useParams } from 'next/navigation';
import { FileText } from 'lucide-react';
import { EmptyState,GlassPanel,PageHero,PageShell } from '@/components/layout/PageChrome';
import { getLegalPage,type LegalPage } from '@/lib/legal-api';

import { sanitizeCmsHtml } from '@/lib/sanitize-cms-html';

export default function LegalPageScreen(){
  const params=useParams<{slug:string}>();
  const [page,setPage]=useState<LegalPage|null>(null);
  const [loading,setLoading]=useState(true);
  useEffect(()=>{getLegalPage(params.slug).then(setPage).catch(()=>setPage(null)).finally(()=>setLoading(false));},[params.slug]);
  return <PageShell narrow><PageHero eyebrow="Legal & Compliance" title={page?.title||'Legal Information'} description="Official MaxxPixels policy and compliance information." icon={FileText}/>{page?<GlassPanel><article className="legal-content text-sm leading-7 text-body-text" dangerouslySetInnerHTML={{__html:sanitizeCmsHtml(page.content)}}/></GlassPanel>:!loading?<EmptyState title="Page unavailable" description="This legal page has not been published yet." icon={FileText}/>:null}</PageShell>;
}
