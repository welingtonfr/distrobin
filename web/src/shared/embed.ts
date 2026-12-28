const embedded = /^\/embed(\/|$)/.test(location.pathname)

const params = new URLSearchParams(embedded ? location.search : '')

const theme = params.get('theme')

export const embedTheme = theme === 'light' || theme === 'dark' ? theme : undefined

export const embedToken = params.get('token') ?? ''

export const embedLanguage = params.get('lang')
