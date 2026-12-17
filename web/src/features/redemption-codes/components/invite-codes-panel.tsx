import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'
import { handleServerError } from '@/lib/handle-server-error'

type InviteCode = {
  id: number
  code: string
  status: number
  used_by: number
  created_at: number
}

export function InviteCodesPanel() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [count, setCount] = useState('10')
  const { data } = useQuery({
    queryKey: ['invite-codes'],
    queryFn: async () => {
      const res = await api.get('/api/invite-code/')
      return (res.data?.data ?? []) as InviteCode[]
    },
  })
  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['invite-codes'] })
  const create = useMutation({
    mutationFn: async () =>
      api.post('/api/invite-code/', { count: Number(count) || 1 }),
    onSuccess: invalidate,
    onError: (e) => handleServerError(e, t('Failed to create account')),
  })
  const disable = useMutation({
    mutationFn: async (id: number) => api.put(`/api/invite-code/${id}/disable`),
    onSuccess: invalidate,
    onError: (e) => handleServerError(e, t('Failed to create account')),
  })
  const statusText = (s: number) =>
    s === 1 ? t('Enabled') : s === 3 ? t('Used') : t('Disabled')

  return (
    <div className='mt-8 grid gap-3'>
      <h2 className='text-lg font-semibold'>{t('Invitation codes')}</h2>
      <div className='flex items-center gap-2'>
        <Input
          className='w-24'
          type='number'
          min={1}
          max={100}
          value={count}
          onChange={(e) => setCount(e.target.value)}
        />
        <Button onClick={() => create.mutate()} disabled={create.isPending}>
          {t('Generate invitation codes')}
        </Button>
      </div>
      <div className='grid gap-1 text-sm'>
        {(data ?? []).map((c) => (
          <div key={c.id} className='flex items-center gap-3'>
            <button
              type='button'
              className='font-mono underline-offset-2 hover:underline'
              onClick={() => {
                void navigator.clipboard.writeText(c.code)
                toast.success(t('Copied'))
              }}
            >
              {c.code}
            </button>
            <span>{statusText(c.status)}</span>
            {c.status === 1 && (
              <Button
                size='sm'
                variant='outline'
                onClick={() => disable.mutate(c.id)}
              >
                {t('Disable')}
              </Button>
            )}
          </div>
        ))}
      </div>
    </div>
  )
}
