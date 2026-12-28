import { useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'

export function useAction<T>(action: (input: T) => Promise<unknown>, success: string) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: action,
    onSuccess: () => toast.success(success),
    // também em caso de erro: um envio pela metade já criou a versão
    onSettled: () => client.invalidateQueries(),
  })
}
