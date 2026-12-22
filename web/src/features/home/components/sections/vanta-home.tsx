/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { Link } from '@tanstack/react-router'
import {
  ArrowRight,
  CalendarCheck,
  Code2,
  KeyRound,
  LayoutGrid,
  PawPrint,
  Rocket,
  ShieldCheck,
  Sparkles,
  Zap,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { getLobeIcon } from '@/lib/lobe-icon'

import { VANTA_CHAN } from './vanta-chan'

interface VantaHomeProps {
  isAuthenticated?: boolean
}

const MODELS = [
  {
    name: 'DeepSeek-V4.1-Flash-1214',
    icon: 'DeepSeek.Color',
    tag: 'Popular',
    desc: 'Streaming output with tool calling, suited to long text and coding tasks.',
    chips: ['Streaming', 'Tools', 'Coding'],
    price: '$0.5 / 1M',
  },
  {
    name: 'Qwen',
    icon: 'Qwen.Color',
    tag: 'Recommended',
    desc: 'A broad model family covering chat, coding, image and voice tasks.',
    chips: ['Chat', 'Image', 'Voice'],
    price: '$2 / 1M',
  },
  {
    name: 'agnes-3.0-flash',
    icon: 'AgnesAI.Color',
    tag: 'Fast',
    desc: 'A responsive chat model for everyday questions, writing and summaries.',
    chips: ['Fast', 'Chat', 'Writing'],
    price: '$0.5 / 1M',
  },
  {
    name: 'Hy4',
    icon: 'Hunyuan.Color',
    tag: 'Value',
    desc: 'Strong Chinese understanding and reasoning for work and study.',
    chips: ['Chinese', 'Reasoning', 'Chat'],
    price: '$2 / 1M',
  },
]

const CODE = `from openai import OpenAI

client = OpenAI(
    api_key="your_api_key",
    base_url="https://vanta.loc.cc/v1",
)

response = client.chat.completions.create(
    model="DeepSeek-V4.1-Flash-1214",
    messages=[{"role": "user", "content": "Hello, VantaCode!"}],
)
print(response.choices[0].message.content)`

export function VantaHome(props: VantaHomeProps) {
  const { t } = useTranslation()
  const startTo = props.isAuthenticated ? '/dashboard' : '/sign-up'

  return (
    <div className='vanta-home relative overflow-hidden'>
      <div aria-hidden className='vanta-home-bg' />
      {/* Hero */}
      <section className='relative mx-auto grid max-w-7xl grid-cols-1 items-center gap-10 px-6 pt-16 pb-10 lg:grid-cols-2 lg:pt-20'>
        <div className='landing-animate-fade-up opacity-0'>
          <span className='vanta-pill'>
            <Sparkles className='size-3.5' />
            {t('Invite-only registration · Chat, image and voice models')}
          </span>
          <h1 className='mt-6 text-[clamp(2.6rem,6vw,4.6rem)] leading-[1.12] font-extrabold tracking-tight'>
            {t('One API,')}
            <br />
            <span className='vanta-gradient-text'>{t('every AI model')}</span>
          </h1>
          <p className='text-muted-foreground mt-5 max-w-xl text-base leading-relaxed'>
            {t(
              'VantaCode brings chat, coding, image and voice models into one OpenAI-compatible interface. Add the address and your key in your usual client and start building.'
            )}
          </p>
          <div className='mt-8 flex flex-wrap gap-3'>
            <Link to={startTo} className='vanta-btn-primary group'>
              <Rocket className='size-4 transition-transform group-hover:-translate-y-0.5' />
              {t('Get Started')}
              <ArrowRight className='size-4 transition-transform group-hover:translate-x-0.5' />
            </Link>
            <Link to='/pricing' className='vanta-btn-outline'>
              <LayoutGrid className='size-4' />
              {t('View Pricing')}
            </Link>
          </div>
          <div className='mt-10 flex flex-wrap gap-x-10 gap-y-4'>
            {[
              ['$0.5 / 1M', t('Standard models')],
              ['$2 / 1M', t('Official full-power models')],
              ['$0.01', t('Per image')],
            ].map(([value, label]) => (
              <div key={label}>
                <div className='text-xl font-bold'>{value}</div>
                <div className='text-muted-foreground text-xs'>{label}</div>
              </div>
            ))}
          </div>
          <p className='text-muted-foreground mt-8 text-sm'>
            DeepSeek · Qwen · Agnes · Hy · CosyVoice
          </p>
        </div>

        <div
          className='landing-animate-fade-up relative mx-auto w-full max-w-lg opacity-0'
          style={{ animationDelay: '120ms' }}
        >
          <div aria-hidden className='vanta-mascot-halo' />
          <img
            src={VANTA_CHAN}
            alt='Vanta-chan'
            className='vanta-mascot relative z-10 mx-auto w-full max-w-md rounded-[2rem] object-cover shadow-2xl'
          />
          <div className='vanta-float-card top-6 -left-2 sm:left-0'>
            <span className='flex items-center gap-1.5 text-xs font-semibold'>
              <span className='relative flex size-2'>
                <span className='absolute h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75' />
                <span className='relative size-2 rounded-full bg-emerald-500' />
              </span>
              {t('API status')}
            </span>
            <span className='text-muted-foreground text-xs'>
              {t('All systems normal')}
            </span>
          </div>
          <div
            className='vanta-float-card top-10 right-0'
            style={{ animationDelay: '0.8s' }}
          >
            <span className='text-sm font-medium'>
              {t('Meow~ shall we code together today?')}
            </span>
          </div>
          <div
            className='vanta-float-card right-2 bottom-16'
            style={{ animationDelay: '1.6s' }}
          >
            <span className='text-muted-foreground text-xs'>
              {t('Daily check-in')}
            </span>
            <span className='text-base font-bold'>{t('$0.5–3 credited')}</span>
          </div>
        </div>
      </section>

      {/* Models */}
      <section className='relative mx-auto max-w-7xl px-6 py-12'>
        <div className='mb-8 flex flex-wrap items-end justify-between gap-4'>
          <div>
            <h2 className='flex items-center gap-2 text-3xl font-extrabold'>
              <span className='vanta-icon-tile'>
                <LayoutGrid className='size-5' />
              </span>
              {t('Popular models')}
              <PawPrint className='size-5 text-pink-400' />
            </h2>
            <p className='text-muted-foreground mt-2 text-sm'>
              {t('Pick by task, pay by usage, prices shown up front.')}
            </p>
          </div>
          <Link
            to='/pricing'
            className='group text-primary flex items-center gap-1 text-sm font-semibold'
          >
            {t('View all models')}
            <ArrowRight className='size-4 transition-transform group-hover:translate-x-0.5' />
          </Link>
        </div>
        <div className='grid grid-cols-1 gap-5 sm:grid-cols-2 xl:grid-cols-4'>
          {MODELS.map((model, index) => (
            <article
              key={model.name}
              className='vanta-card landing-animate-fade-up opacity-0'
              style={{ animationDelay: `${index * 90}ms` }}
            >
              <div className='flex items-start justify-between'>
                <span className='flex size-12 items-center justify-center'>
                  {getLobeIcon(model.icon, 40)}
                </span>
                <span className='vanta-tag'>{t(model.tag)}</span>
              </div>
              <h3 className='mt-4 text-lg font-bold break-all'>{model.name}</h3>
              <p className='text-muted-foreground mt-2 min-h-16 text-sm leading-relaxed'>
                {t(model.desc)}
              </p>
              <div className='mt-3 flex flex-wrap gap-1.5'>
                {model.chips.map((chip) => (
                  <span key={chip} className='vanta-chip'>
                    {t(chip)}
                  </span>
                ))}
              </div>
              <div className='mt-5 flex items-end justify-between'>
                <div>
                  <div className='text-muted-foreground text-xs'>
                    {t('Input & output')}
                  </div>
                  <div className='text-lg font-extrabold'>{model.price}</div>
                </div>
              </div>
              <Link to='/pricing' className='vanta-card-btn group'>
                {t('Use now')}
                <ArrowRight className='size-4 transition-transform group-hover:translate-x-0.5' />
              </Link>
            </article>
          ))}
        </div>
      </section>

      {/* Check-in + steps */}
      <section className='relative mx-auto grid max-w-7xl grid-cols-1 gap-5 px-6 py-8 lg:grid-cols-2'>
        <div className='vanta-panel'>
          <div className='flex flex-wrap items-center justify-between gap-3'>
            <h2 className='flex items-center gap-2 text-2xl font-extrabold'>
              <CalendarCheck className='text-primary size-6' />
              {t('Daily check-in')}
            </h2>
            <Link
              to={startTo}
              className='vanta-btn-primary !px-4 !py-2 text-sm'
            >
              {t('Check in now')}
            </Link>
          </div>
          <p className='text-muted-foreground mt-3 text-sm leading-relaxed'>
            {t(
              'New accounts receive $5 credited. Check in daily for $0.5–3 credited, with streak bonuses of $1 / $2 / $5 / $10 at 3 / 7 / 15 / 30 days.'
            )}
          </p>
          <div className='mt-6 grid grid-cols-7 gap-2 text-center'>
            {['0.5', '1', '1.5', '2', '2.5', '3', '10'].map((value, i) => (
              <div key={value} className='flex flex-col items-center gap-1.5'>
                <span
                  className={
                    i === 3
                      ? 'vanta-check-day vanta-check-day-active'
                      : 'vanta-check-day'
                  }
                >
                  <PawPrint className='size-4' />
                </span>
                <span className='text-muted-foreground text-[11px]'>
                  +{value}$
                </span>
              </div>
            ))}
          </div>
          <div className='bg-muted mt-6 h-2.5 overflow-hidden rounded-full'>
            <div className='vanta-progress h-full w-[71%] rounded-full' />
          </div>
          <p className='text-muted-foreground mt-3 text-xs'>
            {t(
              'Top up with a redemption code: ¥10 → $10 credited, ¥30 → $36 credited, ¥50 → $70 credited. QQ group 1094669183.'
            )}
          </p>
        </div>

        <div className='vanta-panel'>
          <h2 className='flex items-center gap-2 text-2xl font-extrabold'>
            <Zap className='text-primary size-6' />
            {t('Start in three steps')}
          </h2>
          <p className='text-muted-foreground mt-3 text-sm'>
            {t('No complex setup, connect in minutes.')}
          </p>
          <div className='mt-8 grid grid-cols-3 gap-3 text-center'>
            {[
              [
                KeyRound,
                t('Create account'),
                t('Get an invite code in QQ group 1094669183'),
              ],
              [LayoutGrid, t('Pick a model'), t('Choose from the model plaza')],
              [
                Rocket,
                t('Start calling'),
                t('Copy the code and run your first request'),
              ],
            ].map(([Icon, title, desc]) => {
              const StepIcon = Icon as typeof KeyRound
              return (
                <div key={title as string} className='group'>
                  <span className='vanta-step-icon'>
                    <StepIcon className='size-6' />
                  </span>
                  <div className='mt-3 font-bold'>{title as string}</div>
                  <div className='text-muted-foreground mt-1 text-xs leading-relaxed'>
                    {desc as string}
                  </div>
                </div>
              )
            })}
          </div>
          <div className='text-muted-foreground mt-8 flex flex-wrap justify-center gap-x-8 gap-y-2 text-xs'>
            <span className='flex items-center gap-1.5'>
              <ShieldCheck className='size-4' /> {t('Secure keys')}
            </span>
            <span className='flex items-center gap-1.5'>
              <Zap className='size-4' /> {t('Streaming output')}
            </span>
            <span className='flex items-center gap-1.5'>
              <Code2 className='size-4' /> {t('Tool calling')}
            </span>
          </div>
        </div>
      </section>

      {/* Code */}
      <section className='relative mx-auto grid max-w-7xl grid-cols-1 items-center gap-8 px-6 py-12 lg:grid-cols-5'>
        <div className='lg:col-span-2'>
          <span className='vanta-pill'>{t('Developer friendly')}</span>
          <h2 className='mt-5 text-3xl font-extrabold'>
            {t('A few lines of code to call AI')}
          </h2>
          <p className='text-muted-foreground mt-4 text-sm leading-relaxed'>
            {t(
              'OpenAI-compatible format for Python, JavaScript, cURL and more. One interface, many models, streaming and tool calling included.'
            )}
          </p>
          <div className='mt-7 flex flex-wrap gap-3'>
            <Link to={startTo} className='vanta-btn-primary'>
              <Code2 className='size-4' /> {t('Quick start')}
            </Link>
            <Link to='/pricing' className='vanta-btn-outline'>
              {t('Browse models')}
            </Link>
          </div>
        </div>
        <div className='relative lg:col-span-3'>
          <pre className='vanta-code overflow-x-auto p-6 text-[13px] leading-relaxed'>
            <code>{CODE}</code>
          </pre>
          <div className='vanta-float-card right-4 -bottom-5 hidden sm:flex'>
            <span className='text-sm font-medium'>
              {t('Code not running? Ask meow~')}
            </span>
          </div>
        </div>
      </section>

      {/* CTA */}
      <section className='relative mx-auto max-w-7xl px-6 pt-6 pb-16'>
        <div className='vanta-cta relative overflow-hidden rounded-[2rem] px-8 py-10 text-white'>
          <PawPrint
            aria-hidden
            className='absolute top-6 right-40 size-8 opacity-30'
          />
          <Sparkles
            aria-hidden
            className='absolute right-24 bottom-8 size-6 opacity-40'
          />
          <div className='relative flex flex-wrap items-center justify-between gap-6'>
            <div>
              <h2 className='text-3xl font-extrabold'>
                {t('Ready to start?')}
              </h2>
              <p className='mt-2 text-sm text-white/85'>
                {t(
                  'Register with an invite code and receive $5 credited. QQ group 1094669183.'
                )}
              </p>
            </div>
            <Link
              to={startTo}
              className='group inline-flex items-center gap-2 rounded-full bg-white px-6 py-3 font-bold text-violet-700 shadow-lg transition hover:-translate-y-0.5'
            >
              {t('Get Started')}
              <ArrowRight className='size-4 transition-transform group-hover:translate-x-0.5' />
            </Link>
          </div>
        </div>
      </section>
    </div>
  )
}
