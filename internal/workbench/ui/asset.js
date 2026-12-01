export function bindAsset(target, read, set, process, report) {
  target.querySelector('button').addEventListener('click', () => {
    try {
      const request = {
        ...read(),
        actions: [],
        intermissions: []
      };
      set(request);
      process(request);
    } catch (error) {
      report(error);
    }
  });
}
