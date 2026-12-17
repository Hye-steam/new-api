import { useTranslation } from 'react-i18next'

import { SectionPageLayout } from '@/components/layout'

import { InviteCodesPanel } from './components/invite-codes-panel'

export function InviteCodes() {
  const { t } = useTranslation()
  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>{t('Invitation codes')}</SectionPageLayout.Title>
      <SectionPageLayout.Content>
        <InviteCodesPanel />
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
