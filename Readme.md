What does this tool do:
- it works in two ways 
  - dm migrate --region --from aws --to grafana - This goes and gets all the custom dashboards that are present in aws account. it lists all of them. once you select them with from list ( one or many), their equivalent is created is created in a folder named gradana with <dashboard>.json.
  - dm migrate --from-file <filename> --output <filename> - if no output is given, then it is saved under with <dashboard>.json
  - dm migrate --from-folder <folderpath> --output <folderpath> - if no output is given, then it is saved under grafana_dashboards and each dashboard under different file with <dashboard>.json
  
  The tool is to be written in golang with bubble tea framework.
