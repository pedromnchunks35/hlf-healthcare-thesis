# General config tips
- Specify the latest stable API version
- Save the config file in a version control (git) before push the config to the cluster
- Write cofigs in YAML over JSON
- Group related objects into a single file every time that makes sense
- kubectl can be used over a directory
- Dont specify default values because simple configs makes it less error founding
- Put object descriptions in annotations