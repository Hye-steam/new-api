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
  Check,
  Clock3,
  Code2,
  Copy,
  Crown,
  Gift,
  Heart,
  KeyRound,
  LayoutGrid,
  PawPrint,
  Rocket,
  ShieldCheck,
  Sparkles,
  Zap,
} from 'lucide-react'
import { useState } from 'react'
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

const CODE_TABS: Record<string, string> = {
  Python: CODE,
  cURL: `curl https://vanta.loc.cc/v1/chat/completions \\
  -H "Authorization: Bearer your_api_key" \\
  -H "Content-Type: application/json" \\
  -d '{"model":"DeepSeek-V4.1-Flash-1214","messages":[{"role":"user","content":"Hello, VantaCode!"}]}'`,
  JavaScript: `import OpenAI from 'openai'

const client = new OpenAI({
  apiKey: 'your_api_key',
  baseURL: 'https://vanta.loc.cc/v1',
})

const response = await client.chat.completions.create({
  model: 'DeepSeek-V4.1-Flash-1214',
  messages: [{ role: 'user', content: 'Hello, VantaCode!' }],
})
console.log(response.choices[0].message.content)`,
}

export function VantaHome(props: VantaHomeProps) {
  const { t } = useTranslation()
  const [codeTab, setCodeTab] = useState('Python')
  const [copied, setCopied] = useState(false)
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
          <div className='mt-10 flex flex-wrap gap-x-8 gap-y-4'>
            {[
              [ShieldCheck, '$0.5 / 1M', t('Standard models')],
              [Zap, '$2 / 1M', t('Official full-power models')],
              [Gift, '$0.01', t('Per image')],
            ].map(([Icon, value, label]) => {
              const StatIcon = Icon as typeof ShieldCheck
              return (
                <div
                  key={label as string}
                  className='flex items-center gap-2.5'
                >
                  <StatIcon className='size-6 text-violet-500' />
                  <div>
                    <div className='text-lg leading-tight font-extrabold'>
                      {value as string}
                    </div>
                    <div className='text-muted-foreground text-xs'>
                      {label as string}
                    </div>
                  </div>
                </div>
              )
            })}
          </div>
          <p className='text-muted-foreground mt-8 text-sm font-medium'>
            DeepSeek · Qwen · Agnes · Hy · CosyVoice
          </p>
        </div>

        <div
          className='landing-animate-fade-up relative mx-auto w-full max-w-lg opacity-0'
          style={{ animationDelay: '120ms' }}
        >
          <div aria-hidden className='vanta-mascot-halo' />
          <Sparkles aria-hidden className='vanta-sparkle top-4 left-10' />
          <Sparkles
            aria-hidden
            className='vanta-sparkle top-24 right-6'
            style={{ animationDelay: '0.7s' }}
          />
          <PawPrint aria-hidden className='vanta-paw bottom-24 left-2' />
          <PawPrint
            aria-hidden
            className='vanta-paw right-4 bottom-40'
            style={{ animationDelay: '1.1s' }}
          />
          <img
            src={VANTA_CHAN}
            alt='Vanta-chan'
            className='vanta-mascot relative z-10 mx-auto w-full max-w-md object-contain drop-shadow-[0_24px_35px_rgba(124,58,237,0.35)]'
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
            className='vanta-float-card top-1/3 right-0 hidden sm:flex'
            style={{ animationDelay: '1.2s' }}
          >
            <span className='text-muted-foreground flex items-center gap-1 text-xs'>
              <Clock3 className='size-3.5' /> {t('Response')}
            </span>
            <span className='text-base font-bold'>{t('Streaming')}</span>
          </div>
          <div
            className='vanta-float-card right-2 bottom-16'
            style={{ animationDelay: '1.6s' }}
          >
            <span className='text-muted-foreground flex items-center gap-1 text-xs'>
              <Heart className='size-3.5 text-pink-500' />
              {t('Daily check-in')}
            </span>
            <span className='text-base font-bold'>{t('Random $5–20 credited')}</span>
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
              <div className='mt-5 space-y-1 text-sm'>
                <div className='flex justify-between'>
                  <span className='text-muted-foreground'>{t('Input')}</span>
                  <span className='font-extrabold'>{model.price}</span>
                </div>
                <div className='flex justify-between'>
                  <span className='text-muted-foreground'>{t('Output')}</span>
                  <span className='font-extrabold'>{model.price}</span>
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
              <span className='vanta-tag'>{t('Streak bonus')}</span>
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
              'New accounts receive $10 credited. Check in daily for a random $5–20 credited, with random streak bonuses of $5–10 / $10–20 / $20–30 / $30–50 at 3 / 7 / 15 / 30 days.'
            )}
          </p>
          <div className='mt-6 grid grid-cols-7 gap-2 text-center'>
            {[
              ['Mon', '5'],
              ['Tue', '8'],
              ['Wed', '11'],
              ['Thu', '14'],
              ['Fri', '17'],
              ['Sat', '20'],
              ['Sun', '20'],
            ].map(([day, value], i) => (
              <div key={day} className='flex flex-col items-center gap-1.5'>
                <span
                  className={
                    i === 3
                      ? 'vanta-check-day vanta-check-day-active'
                      : 'vanta-check-day'
                  }
                >
                  {(() => {
                    const DayIcon = [
                      Check,
                      Check,
                      Check,
                      PawPrint,
                      Gift,
                      PawPrint,
                      Crown,
                    ][i]
                    return <DayIcon className='size-4' />
                  })()}
                </span>
                <span className='text-muted-foreground text-[11px]'>
                  {t(day)}
                </span>
                <span className='text-[11px] font-semibold'>+{value}$</span>
              </div>
            ))}
          </div>
          <div className='mt-6 flex items-center gap-3'>
            <img
              src={VANTA_CHAN}
              alt=''
              aria-hidden
              className='-mb-2 w-14 shrink-0 object-contain'
            />
            <div className='min-w-0 flex-1'>
              <div className='bg-muted h-2.5 overflow-hidden rounded-full'>
                <div className='vanta-progress h-full w-[71%] rounded-full' />
              </div>
              <p className='text-muted-foreground mt-2 text-xs'>
                {t('Keep the streak going for bigger bonuses')}
              </p>
            </div>
            <span className='text-sm font-extrabold text-violet-600'>71%</span>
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
          <div className='relative mt-8 grid grid-cols-3 gap-3 text-center'>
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
            ].map(([Icon, title, desc], index) => {
              const StepIcon = Icon as typeof KeyRound
              return (
                <div key={title as string} className='group relative'>
                  {index < 2 && (
                    <ArrowRight
                      aria-hidden
                      className='absolute top-5 -right-3 size-4 text-violet-300'
                    />
                  )}
                  <span className={`vanta-step-icon vanta-step-icon-${index}`}>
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
          <ul className='mt-6 space-y-2.5 text-sm font-medium'>
            {[
              t('One interface, switch models freely'),
              t('Streaming, function and tool calling'),
              t('Clear docs and examples'),
            ].map((item) => (
              <li key={item} className='flex items-center gap-2'>
                <span className='flex size-5 items-center justify-center rounded-full bg-violet-100 text-violet-600 dark:bg-violet-900/50'>
                  <Check className='size-3.5' />
                </span>
                {item}
              </li>
            ))}
          </ul>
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
          <div className='vanta-code overflow-hidden'>
            <div className='flex items-center gap-1 border-b border-white/10 px-4 pt-3'>
              <span className='mr-3 flex gap-1.5 pb-3'>
                <i className='size-2.5 rounded-full bg-rose-400' />
                <i className='size-2.5 rounded-full bg-amber-300' />
                <i className='size-2.5 rounded-full bg-emerald-400' />
              </span>
              {Object.keys(CODE_TABS).map((tab) => (
                <button
                  key={tab}
                  type='button'
                  onClick={() => setCodeTab(tab)}
                  className={
                    codeTab === tab
                      ? 'rounded-t-lg bg-white/10 px-3 py-2 text-xs font-bold text-white'
                      : 'px-3 py-2 text-xs text-white/55 transition hover:text-white'
                  }
                >
                  {tab}
                </button>
              ))}
              <button
                type='button'
                aria-label={t('Copy code')}
                className='mb-2 ml-auto flex items-center gap-1 rounded-md px-2 py-1 text-xs text-white/70 transition hover:bg-white/10 hover:text-white'
                onClick={() => {
                  void navigator.clipboard?.writeText(CODE_TABS[codeTab])
                  setCopied(true)
                  window.setTimeout(() => setCopied(false), 1600)
                }}
              >
                {copied ? (
                  <Check className='size-3.5' />
                ) : (
                  <Copy className='size-3.5' />
                )}
                {copied ? t('Copied') : t('Copy')}
              </button>
            </div>
            <pre className='overflow-x-auto p-6 text-[13px] leading-relaxed'>
              <code>{CODE_TABS[codeTab]}</code>
            </pre>
            <div className='flex items-center gap-2 border-t border-white/10 px-6 py-3 text-xs text-white/60'>
              <span className='size-2 rounded-full bg-emerald-400' />
              200 OK
              <span className='ml-auto'>https://vanta.loc.cc/v1</span>
            </div>
          </div>
          <a
            href='https://qm.qq.com/q/2CBjC0r1JK'
            target='_blank'
            rel='noreferrer'
            aria-label={t('Ask in QQ group 1094669183')}
            className='group absolute right-4 -bottom-8 hidden items-end gap-1 sm:flex'
          >
            <div className='vanta-float-card !static transition group-hover:-translate-y-1'>
              <span className='text-sm font-medium'>
                {t('Code not running? Ask meow~')}
              </span>
              <span className='text-xs font-bold text-violet-600'>
                QQ {t('group')} 1094669183
              </span>
            </div>
            <img
              src={VANTA_CHAN}
              alt=''
              aria-hidden
              className='size-16 rounded-full border-2 border-white object-cover object-top shadow-lg transition group-hover:scale-105 dark:border-violet-300/40'
            />
          </a>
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
                  'Register with an invite code and receive $10 credited. QQ group 1094669183.'
                )}
              </p>
            </div>
            <div className='flex flex-wrap items-center gap-3'>
              <Link
                to={startTo}
                className='group inline-flex items-center gap-2 rounded-full bg-white px-6 py-3 font-bold text-violet-700 shadow-lg transition hover:-translate-y-0.5'
              >
                {t('Get Started')}
                <ArrowRight className='size-4 transition-transform group-hover:translate-x-0.5' />
              </Link>
              <a
                href='https://qm.qq.com/q/2CBjC0r1JK'
                target='_blank'
                rel='noreferrer'
                className='inline-flex items-center gap-2 rounded-full border border-white/50 px-6 py-3 font-bold transition hover:-translate-y-0.5'
              >
                QQ 1094669183
              </a>
            </div>
            <div className='relative hidden shrink-0 md:block'>
              <img
                src={VANTA_CHAN}
                alt=''
                aria-hidden
                className='-mb-10 w-36 object-contain drop-shadow-[0_16px_24px_rgba(0,0,0,0.3)]'
              />
              <span className='absolute top-2 -left-24 rounded-2xl bg-white px-3 py-1.5 text-xs font-bold whitespace-nowrap text-violet-700 shadow'>
                {t('Come play with me~')}
              </span>
            </div>
          </div>
        </div>
      </section>
    </div>
  )
}
