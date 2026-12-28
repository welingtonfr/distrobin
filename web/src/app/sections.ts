import { isAdmin, isSuperadmin } from '@/features/auth/api'
import { CategoriesPage } from '@/features/categories/pages/CategoriesPage'
import { SettingsPage } from '@/features/settings/pages/SettingsPage'
import { UsersPage } from '@/features/users/pages/UsersPage'

export const sections = [
  { path: 'categories', label: 'nav.categories', allowed: isAdmin, Page: CategoriesPage },
  { path: 'users', label: 'nav.users', allowed: isAdmin, Page: UsersPage },
  { path: 'settings', label: 'nav.settings', allowed: isSuperadmin, Page: SettingsPage },
] as const
