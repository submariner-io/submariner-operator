/*
SPDX-License-Identifier: Apache-2.0

Copyright Contributors to the Submariner project.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package network

import (
	"context"
	"slices"
	"strings"

	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	controllerClient "sigs.k8s.io/controller-runtime/pkg/client"
)

func FindPodCommandParameter(ctx context.Context, client controllerClient.Client, labelSelector, parameter string) (string, error) {
	pod, err := FindPod(ctx, client, labelSelector)

	if err != nil || pod == nil {
		return "", err
	}

	for i := range pod.Spec.Containers {
		args := slices.Concat(pod.Spec.Containers[i].Command, pod.Spec.Containers[i].Args)

		// For repeated flags the last occurrence wins, so keep scanning
		// after a match instead of returning the first one.
		value, found := "", false

		for j, arg := range args {
			// Handle the "--param value" form.
			if arg == parameter {
				// The next argument is the value unless it is another option.
				if j+1 < len(args) && !strings.HasPrefix(args[j+1], "-") {
					value, found = args[j+1], true
				}

				continue
			}

			if v, ok := strings.CutPrefix(arg, parameter+"="); ok {
				value, found = v, true
				continue
			}

			// Handling the case where the command is in the form of /bin/sh -c exec ....
			if strings.Contains(arg, " ") {
				for subArg := range strings.SplitSeq(arg, " ") {
					if v, ok := strings.CutPrefix(subArg, parameter+"="); ok {
						value, found = v, true
					}
				}
			}
		}

		if found {
			return value, nil
		}
	}

	return "", nil
}

//nolint:nilnil // Intentional as the purpose is to find.
func FindPod(ctx context.Context, client controllerClient.Client, labelSelector string) (*corev1.Pod, error) {
	selector, err := labels.Parse(labelSelector)
	if err != nil {
		return nil, errors.WithMessagef(err, "error parsing label selector %q", labelSelector)
	}

	pods := &corev1.PodList{}

	err = client.List(ctx, pods, controllerClient.InNamespace(""), controllerClient.MatchingLabelsSelector{Selector: selector})
	if err != nil {
		return nil, errors.WithMessagef(err, "error listing Pods by label selector %q", labelSelector)
	}

	if len(pods.Items) == 0 {
		return nil, nil
	}

	return &pods.Items[0], nil
}
