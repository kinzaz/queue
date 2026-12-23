{{- define "queue.appName" -}}
{{- .Chart.Name -}}
{{- end -}}

{{- define "queue.instanceName" -}}
{{- .Release.Name -}}
{{- end -}}

{{- define "queue.apiName" -}}
api
{{- end -}}

{{- define "queue.webName" -}}
web
{{- end -}}

{{- define "queue.configName" -}}
queue-config
{{- end -}}