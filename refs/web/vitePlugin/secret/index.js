export function AddSecret(...secrets) {
  if (!secrets || secrets.length < 2) {
    secrets = ['','']
  }
  global['gva-secret'] = secrets[0]
  global['gva-project-name'] = secrets[1]
}
