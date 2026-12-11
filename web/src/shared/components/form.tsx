import { useTranslation } from 'react-i18next'
import { useId, useState, type ComponentProps, type ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export function Field({ label, ...props }: ComponentProps<typeof Input> & { label: string }) {
  const id = useId()
  return (
    <div className="space-y-2">
      <Label htmlFor={id}>{label}</Label>
      <Input id={id} {...props} />
    </div>
  )
}

type FormDialogProps = {
  title: string
  trigger?: ReactNode
  open?: boolean
  onOpenChange?: (open: boolean) => void
  submitLabel?: string
  pending: boolean
  onSubmit: (data: FormData) => Promise<unknown>
  children?: ReactNode
}

/** Dialog com formulário: fecha só se a ação der certo. Sem campos, vira confirmação. */
export function FormDialog({ title, trigger, open: controlledOpen, onOpenChange, submitLabel, pending, onSubmit, children }: FormDialogProps) {
  const { t } = useTranslation()
  const [ownOpen, setOwnOpen] = useState(false)
  const open = controlledOpen ?? ownOpen
  const setOpen = onOpenChange ?? setOwnOpen
  return (
    <Dialog open={open} onOpenChange={(next) => (next || !pending) && setOpen(next)}>
      {trigger && <DialogTrigger asChild>{trigger}</DialogTrigger>}
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription className="sr-only">{title}</DialogDescription>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={(event) => {
            event.preventDefault()
            onSubmit(new FormData(event.currentTarget)).then(
              () => setOpen(false),
              () => {}, // o erro já virou toast; o dialog fica aberto
            )
          }}
        >
          {children}
          <Button type="submit" className="w-full" disabled={pending}>
            {pending ? t('common.wait') : (submitLabel ?? t('common.save'))}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  )
}
