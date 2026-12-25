package main

type Service struct {
	Name       string
	Selector   map[string]string
	TargetPort int
}

func SelectContainers(
	containers []Container,
	selector map[string]string,
) []Container {
	res := []Container{}

	for _, icont := range containers {
		all_in := true
		if !icont.Running {
			continue
		}
		for key, filt := range selector {
			if val, ok := icont.Labels[key]; !ok || val != filt {
				all_in = false
			}
		}
		if all_in {
			res = append(res, icont)
		}
	}

	return res
}
