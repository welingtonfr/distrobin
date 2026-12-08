import { useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { api } from '../api'
import { Brand } from '../components/Brand'
import { ThemeToggle } from '../components/ThemeToggle'
import { Field } from '../components/form'
import { useAction } from '../hooks'

export function AuthPage() {
  const navigate = useNavigate()
  const client = useQueryClient()
  const submit = useAction(async (form: FormData) => {
    await api.post('auth/login', { json: Object.fromEntries(form) })
    client.clear()
    navigate('/')
  }, 'Bem-vindo')

  return (
    <main className="grid min-h-svh md:grid-cols-2">
      <div className="flex flex-col justify-end gap-3 bg-foreground p-8 text-background md:p-12">
        <p className="font-mono text-4xl font-semibold md:text-6xl">
          <Brand large />
        </p>
        <p className="font-mono text-sm">linux · windows · macos · android · ios</p>
      </div>
      <div className="relative flex items-center justify-center p-8">
        <div className="absolute top-4 right-4">
          <ThemeToggle />
        </div>
        <form
          className="w-full max-w-xs space-y-4"
          onSubmit={(event) => {
            event.preventDefault()
            submit.mutate(new FormData(event.currentTarget))
          }}
        >
          <h1 className="text-2xl font-semibold tracking-tight">Entrar</h1>
          <Field label="E-mail" name="email" type="email" autoComplete="email" required />
          <Field label="Senha" name="password" type="password" autoComplete="current-password" maxLength={128} required />
          <Button type="submit" className="w-full" disabled={submit.isPending}>
            Entrar
          </Button>
        </form>
      </div>
    </main>
  )
}
