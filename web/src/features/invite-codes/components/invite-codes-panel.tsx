import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { EmptyState } from '@/components/empty-state'
import { LoadingState } from '@/components/loading-state'
import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { api } from '@/lib/api'
import { formatTimestampToDate } from '@/lib/format'
import { handleServerError } from '@/lib/handle-server-error'

type InviteCode = {
  id: number
  code: string
  status: number
  used_by: number
  created_at: number
  used_at: number
}

export function InviteCodesPanel() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [count, setCount] = useState('10')
  const { data, isLoading } = useQuery({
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

  const codes = data ?? []
  let body
  if (isLoading) {
    body = (
      <TableRow>
        <TableCell colSpan={7}>
          <LoadingState className='min-h-[160px]' />
        </TableCell>
      </TableRow>
    )
  } else if (codes.length === 0) {
    body = (
      <TableRow>
        <TableCell colSpan={7} className='p-0'>
          <EmptyState className='min-h-[160px]' />
        </TableCell>
      </TableRow>
    )
  } else {
    body = codes.map((c) => {
      let badge
      if (c.status === 1) {
        badge = (
          <StatusBadge label={t('Enabled')} variant='success' copyable={false} />
        )
      } else if (c.status === 3) {
        badge = (
          <StatusBadge label={t('Used')} variant='neutral' copyable={false} />
        )
      } else {
        badge = (
          <StatusBadge label={t('Disabled')} variant='danger' copyable={false} />
        )
      }
      return (
        <TableRow key={c.id}>
          <TableCell className='text-muted-foreground'>{c.id}</TableCell>
          <TableCell>
            <span className='inline-flex items-center gap-1'>
              <code className='bg-muted rounded-md px-2 py-1 font-mono text-sm'>
                {c.code}
              </code>
              <CopyButton value={c.code} size='icon' />
            </span>
          </TableCell>
          <TableCell>{badge}</TableCell>
          <TableCell className='whitespace-nowrap'>
            {formatTimestampToDate(c.created_at)}
          </TableCell>
          <TableCell>{c.used_by || '-'}</TableCell>
          <TableCell className='whitespace-nowrap'>
            {formatTimestampToDate(c.used_at)}
          </TableCell>
          <TableCell className='text-right'>
            {c.status === 1 && (
              <Button
                size='sm'
                variant='outline'
                disabled={disable.isPending}
                onClick={() => disable.mutate(c.id)}
              >
                {t('Disable')}
              </Button>
            )}
          </TableCell>
        </TableRow>
      )
    })
  }

  return (
    <div className='grid gap-4'>
      <div className='flex flex-wrap items-end gap-3'>
        <div className='grid gap-1.5'>
          <Label htmlFor='invite-code-count'>{t('Count')}</Label>
          <Input
            id='invite-code-count'
            className='w-28'
            type='number'
            min={1}
            max={100}
            value={count}
            onChange={(e) => setCount(e.target.value)}
          />
        </div>
        <Button onClick={() => create.mutate()} disabled={create.isPending}>
          <Plus />
          {t('Generate invitation codes')}
        </Button>
        <CopyButton
          variant='outline'
          size='default'
          value={codes
            .filter((c) => c.status === 1)
            .map((c) => c.code)
            .join('\n')}
        >
          批量复制可用邀请码
        </CopyButton>
        {!isLoading && (
          <span className='text-muted-foreground ml-auto text-sm'>
            {codes.length}
          </span>
        )}
      </div>
      <div className='overflow-x-auto rounded-lg border'>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className='w-16'>ID</TableHead>
              <TableHead>{t('Invitation code')}</TableHead>
              <TableHead className='w-28'>{t('Status')}</TableHead>
              <TableHead className='w-44'>{t('Created At')}</TableHead>
              <TableHead className='w-28'>{t('User ID')}</TableHead>
              <TableHead className='w-44'>{t('Used')}</TableHead>
              <TableHead className='w-24 text-right'>{t('Actions')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>{body}</TableBody>
        </Table>
      </div>
    </div>
  )
}
