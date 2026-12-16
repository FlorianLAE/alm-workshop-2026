{{/* dev-alm-workshop-2026-app or tst-alm-workshop-2026-app, the same names as before */}}
{{- define "alm-workshop.name" -}}
{{ .Values.env }}-alm-workshop-2026-app
{{- end }}
