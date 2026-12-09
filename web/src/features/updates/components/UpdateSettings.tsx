import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import type { Package } from '@/features/packages/api'
import { api } from '@/shared/api'
import { useAction } from '@/shared/hooks/useAction'

const keyCommands = `openssl genpkey -algorithm ed25519 -out key.pem
openssl pkey -in key.pem -pubout -out public.pem`

function Snippet({ title, code }: { title: string; code: string }) {
  return (
    <div className="space-y-2">
      <h2 className="text-sm font-medium">{title}</h2>
      <pre className="overflow-x-auto border bg-muted p-3 font-mono text-xs">{code}</pre>
    </div>
  )
}

export function UpdateSettings({ of }: { of: Package }) {
  const { t } = useTranslation()
  const [identifier, setIdentifier] = useState(of.identifier)
  const save = useAction(
    (data: FormData) =>
      api.put(`packages/${of.id}/updates`, {
        json: {
          enabled: data.has('enabled'),
          identifier,
          publicKey: String(data.get('publicKey') ?? ''),
        },
      }),
    t('updates.saved'),
  )
  const endpoint = `${window.location.origin}/api/updates/${of.identifier}?platform=windows&arch=x64&current=1.0.0`

  return (
    <section aria-label={t('updates.title')} className="max-w-2xl space-y-6 py-6">
      <form
        className="space-y-4"
        onSubmit={(event) => {
          event.preventDefault()
          save.mutate(new FormData(event.currentTarget))
        }}
      >
        <label className="flex items-start gap-2 text-sm">
          <input type="checkbox" name="enabled" defaultChecked={of.updatesEnabled} className="mt-1 accent-primary" />
          <span>
            {t('updates.enable')}
            <span className="block text-muted-foreground">{t('updates.enableHint')}</span>
          </span>
        </label>
        <div className="space-y-2">
          <Label htmlFor="identifier">{t('updates.identifier')}</Label>
          <Input
            id="identifier"
            value={identifier}
            onChange={(event) => setIdentifier(event.target.value)}
            maxLength={155}
            spellCheck={false}
            placeholder="com.company.app"
            className="font-mono"
          />
          <p className="text-sm text-muted-foreground">{t('updates.identifierHint')}</p>
          {of.identifier && identifier.trim() !== of.identifier && (
            <p role="alert" className="text-sm text-destructive">{t('updates.identifierChanged')}</p>
          )}
        </div>
        <div className="space-y-2">
          <Label htmlFor="publicKey">{t('updates.publicKey')}</Label>
          <Textarea
            id="publicKey"
            name="publicKey"
            defaultValue={of.publicKey}
            maxLength={1000}
            spellCheck={false}
            placeholder="-----BEGIN PUBLIC KEY-----"
            className="font-mono"
          />
          <p className="text-sm text-muted-foreground">{t('updates.publicKeyHint')}</p>
        </div>
        <Button type="submit" disabled={save.isPending}>
          {save.isPending ? t('common.wait') : t('common.save')}
        </Button>
      </form>
      <Snippet title={t('updates.keys')} code={keyCommands} />
      <p className="text-sm text-muted-foreground">{t('updates.keysHint')}</p>
      {of.updatesEnabled && (
        <>
          <Snippet title={t('updates.endpoint')} code={`curl "${endpoint}"`} />
          <p className="text-sm text-muted-foreground">{t('updates.verifyHint')}</p>
        </>
      )}
    </section>
  )
}
